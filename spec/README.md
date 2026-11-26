# DoMail Platform API Specifications

This directory contains the authoritative, fully self-contained OpenAPI 3.0 specifications for the DoMail platform. These specifications decouple client development (`domail-cli`, SDKs, and third-party integrations) from the internal backend repositories (`domail_srv` and `domail_ui/domail-rest`), enabling clean-room, backend-isolated development.

---

## 1. Architectural Overview

DoMail operates as a distributed microservice platform with two primary outside-facing REST APIs:

```
                            +-------------------------------------------+
                            |                DoMail Client              |
                            |   (domail-cli / SDK / External System)    |
                            +---------------------+---------------------+
                                                  |
                     HTTP Basic Auth              |          JWT Bearer Auth
                  [/ws/domail-input-rest]         |             [/domic]
                             |                    |                 |
                             v                    |                 v
            +--------------------------------+    |   +--------------------------------+
            |      Ingestion REST API        |    |   |      Management REST API       |
            |      (domail_input-ws)         |    |   |         (domail-rest)          |
            |      Default Port: 9090        |    |   |      Default Port: 9091        |
            |       `ingestion.yaml`         |    |   |       `management.yaml`        |
            +--------------------------------+    |   +--------------------------------+
                             |                    |                 |
                             v                    |                 v
            +--------------------------------+    |   +--------------------------------+
            | ActiveMQ Ingestion Queues      |    |   | PostgreSQL Shared Database     |
            | (COM_IN_normal, priority)      |    |   | Configuration, Templates, Logs |
            +--------------------------------+    |   +--------------------------------+
```

| Specification File | Subsystem | Port / Gateway Base | Authentication | Operations | Schemas | Responses | External `$ref` |
|---|---|---|---|---|---|---|---|
| [`ingestion.yaml`](./ingestion.yaml) | `domail_input-ws` | `/ws/domail-input-rest` (port `9090`) | HTTP Basic Auth | 10 | 41 | 8 | **0 (Self-contained)** |
| [`management.yaml`](./management.yaml) | `domail-rest` | `/domic` (port `9091`) | JWT Bearer (`POST /login`) | 131 | 279 | 8 | **0 (Self-contained)** |

---

## 2. Ingestion REST API (`ingestion.yaml`)

### 2.1 Scope & Purpose
The Ingestion REST API handles high-throughput transactional message submissions (email and SMS), communication state polling, and lifecycle run tracking. Messages submitted to this API are validated, assigned an immutable 64-bit communication ID (`id`), persisted to the database and filesystem, and enqueued into ActiveMQ for asynchronous scenario processing (`domail_mime-proc`) and delivery (`domail_mail-sender`).

### 2.2 Server Base Paths
```yaml
servers:
  - url: /ws/domail-input-rest
    description: Production / Reverse Proxy Gateway Context
  - url: http://localhost:9090/domail-input-rest
    description: Local Ingestion Service Direct Port
```

### 2.3 Authentication
- **Mechanism**: HTTP Basic Authentication (`Authorization: Basic <base64(username:password)>`).
- **OpenAPI Declaration**:
  ```yaml
  components:
    securitySchemes:
      basicAuth:
        type: http
        scheme: basic
        description: HTTP Basic Authentication for DoMail Ingestion REST API
  security:
    - basicAuth: []
  ```
- **CLI Configuration**: Flags `--ws-username` and `--ws-password`, environment variables `DOMAIL_WS_USERNAME` and `DOMAIL_WS_PASSWORD`, or parsed from credentials embedded in the base URL (`https://user:pass@host/ws/domail-input-rest`).

### 2.4 Endpoints & Operation Catalog
| HTTP Method | Path | Operation ID | Summary | Request Body | Response (200 OK) |
|---|---|---|---|---|---|
| `POST` | `/email/send` | `emailSendSimple` | Send simple email | `emailSendRequest` | `communicationId` (`{ id: int64 }`) |
| `POST` | `/email/sendAdvanced` | `emailSendAdvanced` | Send advanced email (priority, deduplication, sendTime) | `emailSendAdvancedRequest` | `communicationId` (`{ id: int64 }`) |
| `POST` | `/email/sendWithTemplate` | `emailSendWithTemplate` | Send template-based email (simple) | `emailSendWithTemplateRequest` | `communicationTemplateId` |
| `POST` | `/email/sendWithTemplateAdvanced` | `emailSendWithTemplateAdvanced` | Send template-based email (batch data) | `emailSendWithTemplateAdvancedRequest` | `communicationTemplateId` |
| `POST` | `/sms/send` | `smsSendSimple` | Send simple SMS | `smsSendRequest` | `communicationId` (`{ id: int64 }`) |
| `POST` | `/sms/sendAdvanced` | `smsSendAdvanced` | Send advanced SMS | `smsSendAdvancedRequest` | `communicationId` (`{ id: int64 }`) |
| `GET` | `/communication/{id}/state` | `getCommunicationStateById` | Get processing & delivery state by communication ID | None | `communicationStateType` |
| `GET` | `/communication/extid/{extId}/state` | `getCommunicationStateByExtId` | Get processing & delivery states by external ID | None | `communicationStateResponse` |
| `GET` | `/communication/{id}/detail` | `getCommunicationDetailById` | Get full lifecycle detail (runs, sent emails) by ID | None | `communicationDetail` |
| `GET` | `/communication/extid/{extId}/detail` | `getCommunicationDetailByExtId` | Get full lifecycle details by external ID | None | `array<communicationDetail>` |

### 2.5 Key Schemas & Lifecycle Enums
- **`emailSendRequest`**:
  - `to` (`array<emailAddressType>`, required, max: 100): Array of `{ emailAddress: string, addressName?: string }`.
  - `scenario` (`string`, required): Name of the processing scenario (e.g., `Default_REST`).
  - `subject` (`string`, optional): Subject line.
  - `htmlBody` (`string`, optional): HTML body content.
  - `plainTextBody` (`string`, optional): Plaintext alternative body.
  - `testmode` (`boolean`, default: `false`): If `true`, pipeline executes message generation without external SMTP dispatch.
  - `attachments` (`array<fileHandlerType>`, max: 20): Base64-encoded file attachments (`filename`, `mimeType`, `dataHandler`).
  - `statistics` (`statisticsType`, optional): Categorization metadata (`group`, `category`, `operation`, `tags`).
- **`emailSendAdvancedRequest`** (inherits all fields from `emailSendRequest` via `allOf`):
  - `sysId` (`string`, required, max: 50): Source system identifier (e.g., `DOMAIL-CLI`, `SAP`, `CRM`).
  - `extId` (`string`, required, max: 128): External entity identifier (e.g., invoice number, order ID).
  - `advancedRequestData` (`advancedRequestType`):
    - `priority` (`boolean`): Enqueues to high-priority ActiveMQ channel.
    - `duplicity` (`boolean`): Controls whether duplicate `sysId`+`extId` submissions are rejected or processed.
    - `sendTime` (`date-time`): Scheduled future dispatch timestamp.
  - `additionalContent` (`array<additionalContentType>`): Key-value parameters passed to custom scenario processing scripts.
- **`processingStateType`** (enum):
  `RECEIVED`, `PROCESSING`, `COMPLETE`, `FAILED`, `DUPLICATE`, `BLACKLISTED`, `DISPATCHING`, `DISPATCHED`, `DISPATCH_ERROR`, `CANCELLED`.
- **`deliveryStateType`** (enum):
  `DELIVERY_NONE`, `DELIVERY_UNKNOWN`, `DELIVERY_CONFIRMED`, `DELIVERY_FAILED`, `DELIVERY_AMBIGUOUS`, `DELIVERY_SEEN`.

---

## 3. Management REST API (`management.yaml`)

### 3.1 Scope & Purpose
The Management REST API provides comprehensive administrative, operational, analytical, and configuration capabilities for the DoMail platform. It covers:
- Communication searching, filtering, full run logs, message previews, raw EML downloads, and actions (resend, cancel, reprocess).
- Track-link analytics, click counting, and BOT vs. Human caller evaluation.
- Scenario, FreeMarker template, and JavaScript processing script authoring and testing.
- Blacklist and whitelist administration (recipient block management).
- Multi-tenant and environment profile configuration (cloud tenants, self-hosted instances).
- Aggregation dashboards, timeseries charts, and widget counters.
- Mass batch campaign management and execution.

### 3.2 Consolidation Architecture
The backend `domail-rest` service historically authored its API across 7 modular domain YAML files and 1 shared dictionary file (`domail-common-api.yaml`), with 1,478 external references pointing to root-level types and responses.

`management.yaml` consolidates all 7 domain modules into a single, unified, self-contained specification:
1. **Zero External References**: All 1,478 external references to `domail-common-api.yaml` have been resolved into standard local components:
   - Root primitives and enums (`int64`, `string255`, `callerTypeEnum`, etc.) moved to `#/components/schemas/*`.
   - Common responses (`400`, `401`, `403`, `404`, `default`, etc.) moved to `#/components/responses/*`.
   - Internal references within the common dictionary (`#/string255`, `#/orderEnum`) normalized to `#/components/schemas/*`.
2. **Standard Authentication Contract**: Declared `POST /login` (Spring Security `JWTAuthenticationFilter`) and public `GET /isAlive` healthcheck with `security: []`.
3. **Clean Component Organization**: 131 operations grouped under 9 descriptive OpenAPI tags:
   `Authentication`, `StatusController`, `Communications`, `Configuration`, `Administration`, `Dashboard`, `Campaigns`, `Statistics`, `Settings`.

### 3.3 Server Base Paths
```yaml
servers:
  - url: /domic
    description: Production / Reverse Proxy Gateway Context
  - url: http://localhost:9091/domic
    description: Local Direct Port Context
```

### 3.4 Authentication Handshake
```
   Client                                  Server (domail-rest)
     |                                              |
     |  POST /login {"username","password"}         |
     |--------------------------------------------->|  (JWTAuthenticationFilter)
     |                                              |  Validates LDAP / Local DB
     |  200 OK                                      |
     |  Header: Authorization: Bearer <JWT_TOKEN>   |
     |<---------------------------------------------|
     |                                              |
     |  GET /domic/emailListRequest                 |
     |  Header: Authorization: Bearer <JWT_TOKEN>   |
     |--------------------------------------------->|  (JWTAuthorizationFilter)
     |                                              |  Verifies token signature
     |  200 OK { count: 42, data: [...] }           |
     |<---------------------------------------------|
```

- **Authentication Endpoint**: `POST /login`
  - Servers: `/` (Host root context) or `http://localhost:9091`
  - Body: JSON `{ "username": "admin", "password": "secret" }`
  - Response: HTTP 200 OK with header `Authorization: Bearer <token>`
- **Authorized Calls**: All endpoints under `/domic/**` require the header:
  `Authorization: Bearer <JWT_TOKEN>`
- **Public Exceptions**:
  - `POST /login`: Public credentials authentication (`security: []`).
  - `GET /domic/isAlive`: Public liveness health check (`security: []`).

### 3.5 Domain Catalog Summary (131 Operations)

#### 1. Communications Management (22 Endpoints)
- Search & Filter: `POST /emailListRequest` (accepts pagination `start`, `limit`, `sort`, `order` and `emailRequestFilter`).
- Bulk & Single Actions:
  - `POST /emailRequests/{action}` (actions: `CANCEL`, `RESEND`, `REPROCESS`).
  - `POST /emailRequest/{id}/resend`, `POST /emailRequest/{id}/resend/{address}`.
  - `POST /emailRequest/{id}/reprocess`, `POST /emailRequest/{id}/reprocess/{address}`.
  - `POST /emailRequest/{id}/cancel/{address}`.
- Diagnostics & Payload Inspection:
  - `GET /emailRequest/{id}`, `GET /emailRequest/{id}/detail`, `GET /emailRequest/{id}/addresses`.
  - `GET /emailRequest/{id}/logs`, `GET /emailRequest/{id}/tasks`, `GET /emailRequest/{id}/archive`.
  - `GET /emailRequest/{id}/original` (raw input XML/JSON).
  - `GET /emailRequest/{id}/message/data/{runId}/{messageType}` (raw `.eml` MIME or SMS payload).
  - `GET /emailRequest/{id}/preview/{runId}` (rendered HTML email preview).
  - `GET /emailRequest/{id}/preview/attachment/{filename}`.
- Track-Link & BOT Forensics:
  - `GET /emailRequest/{id}/trackLinks`: Click counts, destination URLs, domains, `openedByUser`, `isTrackPixel`, and `unsubscribeType`.
  - `GET /trackLink/{id}`: Detailed tracklink entity.
  - `GET /trackLinkCaller/{id}`: Device forensics (IP, User Agent, OS, device family).
  - `POST /trackLinkCaller/{id}/evaluate/{callerType}`: Reclassifies caller as `USER` or `BOT`.
- Data Export: `POST /emailRequests/export/{format}` (`XML` or `CSV`).

#### 2. Configuration (Scenarios, Templates, Scripts) (40 Endpoints)
- Processing Scripts: CRUD (`GET`, `POST`, `PUT`, `DELETE /script/{id}`), duplication, code completion (`/script/codeComplete/{type}`), and sandbox testing (`POST /script/test`).
- Scenarios: CRUD (`GET`, `POST`, `PUT`, `DELETE /scenario/{id}`), search (`POST /scenarioListRequest`), duplication, constant overrides, and EML dry-run matching (`POST /scenario/eml/tryQuery`).
- Templates: CRUD (`GET`, `POST`, `PUT`, `DELETE /template/{templateKey}`), search (`POST /templateListRequest`), syntax validation (`POST /template/{templateKey}/validate`), assets upload/delete (pictures, attachments), and placeholder analysis (`POST /templateFile/{templateKey}/{uri}/analyze`).
- Track-Link Definitions: CRUD (`PUT`, `GET`, `POST`, `DELETE /trackLinkDefinition/{id}`), filter (`POST /trackLinkDefinition/filter`).

#### 3. Administration & System Management (39 Endpoints)
- Blacklists: Search (`POST /blacklistListRequest`), actions (`POST /blacklist/{action}`: `ENABLE`, `DISABLE`, `RESET`, `MAKE_GLOBAL`), delete (`DELETE /blacklist/{id}`).
- Whitelists: Search (`POST /whitelistListRequest`), CRUD (`POST /whitelist`, `GET /whitelist/{id}`, `DELETE /whitelist/{id}`).
- Multi-Tenant Instances: Search (`POST /instanceListRequest`), CRUD (`GET /instances`, `POST /instance`, `GET /instance/{code}`, `DELETE /instance/{code}`).
- Users & Roles: CRUD (`POST /userListRequest`, `POST /user`, `GET /user/{uname}`), password reset (`POST /user/password/reset`), roles CRUD.
- System Monitoring: Queues (`GET /queues`, `POST /queues/purge`), services control (`GET /services`, `POST /services/{action}`: `START`, `STOP`), certificates (`GET /certificates/{type}`), updates management, and liveness health check (`GET /isAlive`).

#### 4. Dashboard & Analytics (11 Endpoints)
- Time-Series Charts: `/dashboardTrackLinkUserOpens/chart` (verified human opens), `/dashboardChannels/chart`, `/dashboardScenarios/chart`, `/dashboardErrors/chart`, `/dashboard/main/charts`.
- Summary Widgets: `/dashboardTrackLinkUserOpens/counts`, `/dashboardChannels/counts`, `/dashboardScenarios/counts`, `/dashboardErrors/counts`, `/dashboard/main/widgets`.
- Aggregation Update: `POST /dashboard/updateData` (triggers recalculation of pre-aggregated metric tables for date range).

#### 5. Campaigns (10 Endpoints)
- Campaign CRUD: `GET`, `POST`, `PUT`, `DELETE /campaign/{id}`, search (`POST /campaignListRequest`).
- Execution & Monitoring: `POST /campaign/{id}/start`, `GET /campaign/{id}/status`, `GET /campaign/{id}/history`.
- Data Handling: `POST /campaign/{id}/dataFile`, `POST /campaign/{id}/validate`.

#### 6. Statistics (7 Endpoints)
- Multidimensional breakdowns by group, category, operation, and instance.
- Overview, status, and timerange metrics (`POST /statistics/overview`, `/statistics/status`, `/statistics/timerange`).

#### 7. Settings (1 Endpoint)
- User preferences: `GET /settings/user` and `POST /settings/user`.

---

## 4. Client Code Generation Guide (e.g., `oapi-codegen` for Go)

The specifications in this directory are optimized for standard OpenAPI 3.0 code generators. Because Ingestion and Management belong to distinct microservices with different base paths and authentication schemes, generate separate Go packages for each service.

### 4.1 Generating the Ingestion Client
Create an `oapi-codegen` configuration file (e.g., `ingestion-codegen.yaml`):

```yaml
package: ingestion
generate:
  models: true
  client: true
output: internal/client/ingestion/client.gen.go
```

Generate using `oapi-codegen`:
```bash
oapi-codegen --config ingestion-codegen.yaml spec/ingestion.yaml
```

**Client Instantiation Example**:
```go
package main

import (
    "context"
    "net/http"
    "internal/client/ingestion"
)

type basicAuthTransport struct {
    username string
    password string
    base     http.RoundTripper
}

func (t *basicAuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    req.SetBasicAuth(t.username, t.password)
    return t.base.RoundTrip(req)
}

func NewIngestionClient(baseURL, user, pass string) (*ingestion.Client, error) {
    httpClient := &http.Client{
        Transport: &basicAuthTransport{
            username: user,
            password: pass,
            base:     http.DefaultTransport,
        },
    }
    return ingestion.NewClient(baseURL, ingestion.WithHTTPClient(httpClient))
}
```

### 4.2 Generating the Management Client
Create an `oapi-codegen` configuration file (e.g., `management-codegen.yaml`):

```yaml
package: management
generate:
  models: true
  client: true
output: internal/client/management/client.gen.go
```

Generate using `oapi-codegen`:
```bash
oapi-codegen --config management-codegen.yaml spec/management.yaml
```

**Bearer Auth Client Interceptor Example**:
```go
package main

import (
    "context"
    "net/http"
    "internal/client/management"
)

func WithBearerToken(token string) management.RequestEditorFn {
    return func(ctx context.Context, req *http.Request) error {
        req.Header.Set("Authorization", "Bearer " + token)
        return nil
    }
}

func NewManagementClient(baseURL, jwtToken string) (*management.Client, error) {
    return management.NewClient(baseURL, management.WithRequestEditorFn(WithBearerToken(jwtToken)))
}
```

---

## 5. Guidelines for AI Coding Agents & LLM Tooling

1. **Clean-Room Boundary**:
   - All client data types, schemas, query parameters, enums, and responses are fully declared within `spec/ingestion.yaml` and `spec/management.yaml`.
   - AI agents implementing CLI commands, tests, or mock servers must read from `spec/` directly and NEVER access internal backend repositories (`domail_srv`, `domail-rest`).
2. **Zero External `$ref` Pointers**:
   - Both specification files contain 0 external `$ref` pointers.
   - All references resolve to `#/components/schemas/<Name>` or `#/components/responses/<Name>` within the same file.
3. **Path Construction**:
   - For Ingestion: prepend `/ws/domail-input-rest` (or the configured `--base-url`).
   - For Management: prepend `/domic` for all operations except `POST /login` which operates at host root `/login`.
4. **Error Handling**:
   - All non-2xx responses from Ingestion conform to `#/components/schemas/restErrorResponse` (`{ responseCode, message }`).
   - All non-2xx responses from Management conform to `#/components/schemas/error` (`{ message, detail, field }`).

---

## 6. Verification & Structural Validation

Both specification files are verified to ensure complete self-containment, 0 dangling references, and 100% resolution.

### Verification Results Summary
```
===================================================================================
SPECIFICATION VERIFICATION AUDIT
===================================================================================
Ingestion Specification (spec/ingestion.yaml):
  - OpenAPI Version:           3.0.2
  - Total Lines:               919 lines (24,554 bytes)
  - Paths / Operations:        10 operations
  - Schemas Defined:           41 schemas
  - Responses Defined:          8 responses
  - External $ref Pointers:     0
  - Dangling References:        0
  - Security Schemes:          basicAuth (HTTP Basic)
  - Validation Status:         100% VALID & RESOLVED

Management Specification (spec/management.yaml):
  - OpenAPI Version:           3.0.0
  - Total Lines:               7,824 lines (220,320 bytes)
  - Paths / Operations:        131 operations (incl. POST /login & GET /isAlive)
  - Schemas Defined:           279 schemas (incl. all common dictionary primitives)
  - Responses Defined:          8 responses
  - External $ref Pointers:     0
  - Dangling References:        0
  - Security Schemes:          bearerAuth (HTTP Bearer JWT)
  - Validation Status:         100% VALID & RESOLVED
===================================================================================
```

To re-run independent verification on both specifications:
```bash
node -e "
const fs = require('fs');
['spec/ingestion.yaml', 'spec/management.yaml'].forEach(file => {
  const content = fs.readFileSync(file, 'utf8');
  const lines = content.split(/\r?\n/);
  const schemas = new Set(), responses = new Set();
  let inS = false, inR = false;
  for (const l of lines) {
    if (l.trim().startsWith('#')) continue;
    if (l.startsWith('  schemas:')) { inS = true; inR = false; continue; }
    if (l.startsWith('  responses:')) { inS = false; inR = true; continue; }
    if (l.match(/^[a-zA-Z0-9_-]+:/)) { inS = false; inR = false; continue; }
    const sm = l.match(/^    ([a-zA-Z0-9_-]+):/);
    if (sm) { if (inS) schemas.add(sm[1]); if (inR) responses.add(sm[1]); }
  }
  let ext = 0, dangling = 0;
  for (const l of lines) {
    if (l.trim().startsWith('#')) continue;
    for (const m of l.matchAll(/\\\$ref:\s*['\"]?([^'\"\\s]+)['\"]?/g)) {
      const ref = m[1];
      if (!ref.startsWith('#/components/')) ext++;
      else if (ref.startsWith('#/components/schemas/') && !schemas.has(ref.replace('#/components/schemas/', ''))) dangling++;
      else if (ref.startsWith('#/components/responses/') && !responses.has(ref.replace('#/components/responses/', ''))) dangling++;
    }
  }
  console.log(file + ': extRefs=' + ext + ', dangling=' + dangling + ', schemas=' + schemas.size + ', responses=' + responses.size);
});
"
```

---

## 7. Synchronizing & Updating Specifications

Specifications can be kept up to date or re-synced from a live instance or upstream source using the provided Go utility:

```bash
# Sync from a live DoMail server (cloud tenant or self-hosted instance)
go run ./scripts/sync_specs.go -url https://cloud.domail.io

# Or sync from local development workspaces if available
go run ./scripts/sync_specs.go -local ../..
```

