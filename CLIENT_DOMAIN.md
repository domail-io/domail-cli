# DoMail Client Domain & Architecture Guide

**Document Version**: 2.0.0  
**Target System**: DoMail (DOMIC) Enterprise Communications Platform  
**Target Audience**: External Integrators, CLI Operators, Automation Engineers, AI Agents  
**Scope**: Client-side domain entities, lifecycles, telemetry, security governance, multi-tenant profiles, and external orchestration workflows.

---

## Table of Contents

1. [Executive Architecture & External Client Model](#1-executive-architecture--external-client-model)
   - [1.1 System Boundaries & Black-Box Abstraction](#11-system-boundaries--black-box-abstraction)
   - [1.2 Ingestion & Management Channels (REST vs SMTP vs Edge TP)](#12-ingestion--management-channels-rest-vs-smtp-vs-edge-tp)
   - [1.3 Client Security & Authentication Boundaries](#13-client-security--authentication-boundaries)
2. [Core Entities & Lifecycles](#2-core-entities--lifecycles)
   - [2.1 The 4-Tier Communication Hierarchy](#21-the-4-tier-communication-hierarchy)
     - [Template Execution Topology (Main vs. Sub-Communications)](#template-execution-topology-main-vs-sub-communications)
   - [2.2 The 23-State Lifecycle Model](#22-the-23-state-lifecycle-model)
     - [Processing States (`state`)](#processing-states-state)
     - [Delivery States (`delivery_state`)](#delivery-states-delivery_state)
     - [Run State Aggregation Trigger (`updateReqDeliveryState`)](#run-state-aggregation-trigger-updatereqdeliverystate)
     - [Lifecycle State Transition Diagrams & Error Recovery](#lifecycle-state-transition-diagrams--error-recovery)
   - [2.3 Scenarios & Execution Routing](#23-scenarios--execution-routing)
     - [Standard Default Scenarios](#standard-default-scenarios)
     - [Scenario Matching vs. Processing Scripts](#scenario-matching-vs-processing-scripts)
     - [Scenario Constants (`srv_scenario_constants`)](#scenario-constants-srv_scenario_constants)
   - [2.4 Processing Scripts & Nashorn Plugin Execution Model](#24-processing-scripts--nashorn-plugin-execution-model)
     - [Global Plugin Bindings & Sender Resolution Precedence](#global-plugin-bindings--sender-resolution-precedence)
     - [Script Consolidation & Anti-Proliferation Strategies](#script-consolidation--anti-proliferation-strategies)
   - [2.5 Versioned FreeMarker Templates](#25-versioned-freemarker-templates)
     - [Template Dispatch Architecture & Diagnostics](#template-dispatch-architecture--diagnostics)
     - [Centralized Diagnostics on `mainCommunicationId`](#centralized-diagnostics-on-maincommunicationid)
   - [2.6 Dashboard Aggregations & Analytical Principles](#26-dashboard-aggregations--analytical-principles)
     - [Send-Date vs. Click-Date Cohort Grouping](#send-date-vs-click-date-cohort-grouping)
     - [Tracked Link Opens vs. Unique Email Counts](#tracked-link-opens-vs-unique-email-counts)
     - [Asynchronous Event Ingestion & Aggregation](#asynchronous-event-ingestion--aggregation)
3. [Tracking, Edge Telemetry & Analytics](#3-tracking-edge-telemetry--analytics)
   - [3.1 Edge Tracking Architecture & DMZ Isolation](#31-edge-tracking-architecture--dmz-isolation)
   - [3.2 Tracking Pixel Mechanics](#32-tracking-pixel-mechanics)
   - [3.3 Multi-Tracklink Assignment & Anchor Parsing](#33-multi-tracklink-assignment--anchor-parsing)
   - [3.4 Cryptographic URL Binding & Open Redirect Defense](#34-cryptographic-url-binding--open-redirect-defense)
     - [Token Anatomy: The 6-Part Identifier Tuple](#token-anatomy-the-6-part-identifier-tuple)
     - [HMAC-SHA256 URL Binding & Tamper Rejection](#hmac-sha256-url-binding--tamper-rejection)
     - [Decoupled Key Rotation Lifecycle](#decoupled-key-rotation-lifecycle)
   - [3.5 Human vs. Automated Bot Detection Heuristics](#35-human-vs-automated-bot-detection-heuristics)
     - [Temporal Delta Threshold (30-Second Boundary)](#temporal-delta-threshold-30-second-boundary)
     - [User-Agent & Device Fingerprinting](#user-agent--device-fingerprinting)
     - [Historical IP Reputation Profiling](#historical-ip-reputation-profiling)
     - [Delivery State Outcomes (`DELIVERY_CONFIRMED` vs `DELIVERY_SEEN`)](#delivery-state-outcomes-delivery_confirmed-vs-delivery_seen)
4. [Recipients & Server-Side Blacklist Governance](#4-recipients--server-side-blacklist-governance)
   - [4.1 Recipient Addressing & Multi-Channel Delivery](#41-recipient-addressing--multi-channel-delivery)
   - [4.2 Unsubscribe Lifecycle & RFC 8058 Compliance](#42-unsubscribe-lifecycle--rfc-8058-compliance)
     - [RFC 8058 One-Click HTTP POST vs Interactive HTTP GET Landing Page](#rfc-8058-one-click-http-post-vs-interactive-http-get-landing-page)
     - [Proxy-Aware Dynamic Form Actions](#proxy-aware-dynamic-form-actions)
   - [4.3 Server-Side Blacklist Architecture](#43-server-side-blacklist-architecture)
   - [4.4 Rationale: Server-Side Blacklist Retention vs Client Purging](#44-rationale-server-side-blacklist-retention-vs-client-purging)
     - [1. Immutable Regulatory Audit Trail (GDPR, CAN-SPAM, ePrivacy)](#1-immutable-regulatory-audit-trail-gdpr-can-spam-eprivacy)
     - [2. Decoupling from Client CRM / ERP Synchronization Loops](#2-decoupling-from-client-crm--erp-synchronization-loops)
     - [3. Critical Transactional Exemptions (`unsubscribe.header.apply = false`)](#3-critical-transactional-exemptions-unsubscribeheaderapply--false)
     - [4. Non-Destructive Batch Ingestion](#4-non-destructive-batch-ingestion)
5. [Multi-Tenant & Private Environments](#5-multi-tenant--private-environments)
   - [5.1 Deployment Topologies: Public Cloud vs Self-Hosted Instances](#51-deployment-topologies-public-cloud-vs-self-hosted-instances)
   - [5.2 Endpoint Mapping Matrix](#52-endpoint-mapping-matrix)
   - [5.3 Client Profile Abstraction (`domail-cli`)](#53-client-profile-abstraction-domail-cli)
   - [5.4 Two-Tier Credential & Session Security (Zero Plaintext Secrets)](#54-two-tier-credential--session-security-zero-plaintext-secrets)
     - [Tier 1: Native OS Keyring Storage](#tier-1-native-os-keyring-storage)
     - [Tier 2: Hardened POSIX File Fallback (`0700` / `0600`)](#tier-2-hardened-posix-file-fallback-0700--0600)
     - [Headless Execution & AI Assistant (MCP) Security](#headless-execution--ai-assistant-mcp-security)
6. [Warmup & Delivery Orchestration User Journeys](#6-warmup--delivery-orchestration-user-journeys)
   - [6.1 Deliverability Principles & The Transactional Warmup Strategy](#61-deliverability-principles--the-transactional-warmup-strategy)
     - [The Newsletter Trap](#the-newsletter-trap)
     - [4-Week Transactional Ramp-Up Schedule](#4-week-transactional-ramp-up-schedule)
   - [6.2 User Journey 1: Automated Warmup Campaign Orchestration via CLI](#62-user-journey-1-automated-warmup-campaign-orchestration-via-cli)
   - [6.3 User Journey 2: Multi-Tracklink Distribution & A/B Telemetry Auditing](#63-user-journey-2-multi-tracklink-distribution--ab-telemetry-auditing)
     - [Phase 1: Game State Resolution & Dilemma Generation](#phase-1-game-state-resolution--dilemma-generation)
     - [Phase 2: CLI Batch Dispatch with Tracked Voting Links](#phase-2-cli-batch-dispatch-with-tracked-voting-links)
     - [Phase 3: Live Player Engagement & Voting Telemetry](#phase-3-live-player-engagement--voting-telemetry)
     - [Phase 4: Proactive Engagement Pruning & Re-Engagement Automation](#phase-4-proactive-engagement-pruning--re-engagement-automation)

---

## 1. Executive Architecture & External Client Model

### 1.1 System Boundaries & Black-Box Abstraction

From the perspective of an external application, integration script, or command-line client (`domail-cli`), the DoMail platform is a distributed, high-throughput communications black box. Clients interact with DoMail strictly through well-defined HTTP interfaces. Internal components—such as Java Spring Boot microservices, ActiveMQ message queues, shared network file storage (`domail-fs`), Flyway database migrations, and Nashorn script evaluation—operate entirely behind this boundary.

```
                      EXTERNAL CLIENT REALM (domail-cli, Scripts, CI/CD, CRM)
                   ═══════════════════════════════════════════════════════════════
                                │                           │
             Ingestion REST API │ (HTTP Basic Auth)         │ Management REST API (JWT Bearer)
             POST /email/send   │                           │ GET/POST /rs/...
                                ▼                           ▼
        ┌────────────────────────────────────────────────────────────────────────┐
        │                          TRAEFIK INGRESS PROXY                         │
        └───────────────────┬───────────────────────────────┬────────────────────┘
                            │                               │
 ┌──────────────────────────┼───────────────────────────────┼──────────────────────────┐
 │ DOMAIL CORE CLUSTER      │                               │                          │
 │                          ▼                               ▼                          │
 │               ┌────────────────────┐          ┌────────────────────┐                │
 │               │  domail_input-ws   │          │    domail-rest     │                │
 │               │  (Ingestion Node)  │          │ (Management Node)  │                │
 │               └─────────┬──────────┘          └─────────┬──────────┘                │
 │                         │ ActiveMQ                      │ JPA Native SQL            │
 │                         ▼                               ▼                           │
 │               ┌────────────────────┐          ┌────────────────────┐                │
 │               │  domail_mime-proc  │          │   PostgreSQL DB    │◄───┐           │
 │               │  (Nashorn Engine)  │          │   (Core Storage)   │    │           │
 │               └─────────┬──────────┘          └────────────────────┘    │           │
 │                         │ ActiveMQ                      ▲               │ Sync      │
 │                         ▼                               │ Internal      │ Polling   │
 │               ┌────────────────────┐                    │ Updates       │           │
 │               │ domail_mail-sender │────────────────────┘               │           │
 │               │ (DKIM & SMTP Relay)│                                    │           │
 │               └─────────┬──────────┘                                    │           │
 └─────────────────────────┼───────────────────────────────────────────────┼───────────┘
                           │ Outbound SMTP                                 │
                           ▼                                               │
               ┌───────────────────────┐                                   │
               │ Destination Mail Host │                                   │
               │   (Recipient Inbox)   │                                   │
               └───────────┬───────────┘                                   │
                           │ User clicks link or renders pixel             │
                           ▼                                               │
 ┌─────────────────────────────────────────────────────────────────────────┼───────────┐
 │ DMZ EDGE TELEMETRY REALM                                                │           │
 │                         ▼                                               │           │
 │               ┌────────────────────┐                                    │           │
 │               │   Edge Tracking    │                                    │           │
 │               │  (Tracking Pixel)  │────────────────────────────────────┘           │
 │               │  (Append-Only Log) │   GET /tp/entriesAfter?id=X                    │
 │               └────────────────────┘                                                │
 └─────────────────────────────────────────────────────────────────────────────────────┘
```

The client model requires awareness of three primary operational characteristics:
1. **Asynchronous Ingestion**: When an email dispatch request is accepted via `/ws/domail-input-rest/email/send`, the platform returns immediately with a unique communication identifier (`id`). Acceptance indicates that the payload is syntactically valid and enqueued. Actual rendering, suppression evaluation, DKIM signing, and SMTP transmission occur asynchronously.
2. **Eventual Consistency of Delivery Feedback**: Outbound delivery confirmations, soft/hard bounces, and recipient tracking clicks occur minutes, hours, or days after dispatch. Clients poll for state changes or inspect aggregated analytics.
3. **Decoupled Telemetry Ingestion**: Tracking links and 1x1 pixels resolve against a dedicated DMZ edge service (`/tp`), guaranteeing that internet traffic spikes never degrade core transactional ingestion pipelines.

---

### 1.2 Ingestion & Management Channels (REST vs SMTP vs Edge TP)

DoMail exposes three distinct communication channels, each tailored for a specific network topology and functional requirement:

| Dimension | Management REST API (`/rs`) | Ingestion REST API (`/ws/domail-input-rest`) | Inbound SMTP Gateway | Edge Tracking (`/tp`) |
|---|---|---|---|---|
| **Primary Consumer** | Administrators, `domail-cli`, Dashboards | Enterprise applications, CI/CD pipelines, CLI | Legacy mail clients, SMTP relays, MTAs | End-user email clients, Web browsers |
| **Authentication** | JWT Bearer Token (acquired via `/rs/login`) | HTTP Basic Auth (`ws` credentials) | Network IP whitelisting / SMTP Auth | Stateless cryptographic signature (`v2:checksum`) |
| **Protocol & Methods**| HTTPS / JSON (GET, POST, PUT, DELETE) | HTTPS / JSON (POST `send`, GET `state`/`detail`) | SMTP / EML message stream (Port 25, 587) | HTTPS / HTTP GET (Pixel & Redirection) |
| **Scenario Resolution**| Explicit via entity ID | Explicit via `scenario` field (e.g. `Default_REST`) | Dynamic via scenario matching scripts | Encoded inside track-link token |
| **Payload Format** | Structured REST DTOs | JSON (`to`, `subject`, `htmlBody`, `extId`, `tags`) | Standard RFC 5322 MIME (`.eml` format) | Query parameters (`id`, `redirect`) |
| **Network Location** | Internal / Reverse Proxy (`/rs`) | Internal / Reverse Proxy (`/ws`) | DMZ / Perimeter Mail Relay | DMZ / Public Ingress Proxy (`/tp`) |

#### REST vs. SMTP Ingestion Trade-offs
- **REST Ingestion (`/ws/domail-input-rest/`)**: The modern, high-volume standard for transactional and marketing systems. Provides synchronous confirmation of request ingestion, immediate communication ID assignment, and validation of recipient data before enqueuing.
- **SMTP Ingestion**: Used for legacy application integration where modifying the calling system to use REST is impractical. SMTP ingestion parses raw EML streams and evaluates Spring Expression Language (SpEL) matching scripts against standard email parameters (e.g. subject content, sender address, body text, or attachment presence) to assign the appropriate processing scenario. Incoming SMTP emails do not have a predefined case or scenario, so standard email attributes are inspected to resolve the scenario dynamically.

---

### 1.3 Client Security & Authentication Boundaries

The client boundary enforces strict segregation of duties between operational ingestion and administrative management:

```
┌────────────────────────────────────────────────────────────────────────┐
│ 1. Administrative & Management API (domail-rest /rs)                   │
│    - Credentials: Username + Password exchanged for JWT Bearer Token   │
│    - Endpoints: Scenario config, template design, audit logs, charts   │
│    - Token Lifecycle: 8-hour expiration, auto-refreshed by domail-cli  │
└────────────────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────────────────┐
│ 2. High-Throughput Ingestion API (domail_input-ws /ws)                 │
│    - Credentials: HTTP Basic Auth (dedicated system account 'ws')      │
│    - Endpoints: POST /email/send, POST /email/send/advanced, GET state │
│    - Stateless: Credentials validated per request against Vault / DB   │
└────────────────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────────────────┐
│ 3. Edge Telemetry Service (/tp)                                        │
│    - Credentials: Zero user/password credentials                       │
│    - Protection: HMAC-SHA256 URL binding signature (v2:checksum)       │
│    - Public-Facing: Accepts HTTP GET from untrusted internet clients   │
└────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Core Entities & Lifecycles

### 2.1 The 4-Tier Communication Hierarchy

In DoMail, a communication is not a flat transactional record. It is structured into a 4-tier relational model designed to accommodate multi-recipient rendering, resend lineages, and multi-channel dispatch:

```
┌────────────────────────────────────────────────────────────────────────┐
│ 1. Communication Request (srv_emlreq)                                  │
│    - Primary Key: id (BIGINT sequence)                                 │
│    - Client Tracking: extId (external transaction ID), sysId (source)  │
│    - Scheduling: received_time, send_time (scheduled delivery)        │
│    - Metadata: subject, tags, sender channel, raw payload reference   │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ 1 to N
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ 2. Processing Run (srv_procrun)                                        │
│    - Composite Primary Key: (id, runid)                                │
│    - Configuration: scenario_id, template_id, campaign_id              │
│    - Aggregated States: state (processing), delivery_state (delivery)  │
│    - Execution Lineage: runid = 1 (original), runid = 2, 3... (resends)│
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ 1 to M
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ 3. Physical Message (srv_message)                                      │
│    - Composite Primary Key: (id, num, runid)                           │
│    - Channel: EMAIL or SMS                                             │
│    - Storage: mime_path (path on shared cluster storage)               │
│    - Concrete States: state, delivery_state, sent_time, error_msg       │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ 1 to K
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ 4. Recipient Address (srv_address)                                     │
│    - Attributes: id, num, runid, address_type                          │
│    - Multiple Recipients: Supports multiple TO, CC, and BCC recipients │
│    - Delivery Target: address (RFC email / MSISDN phone number), name  │
└────────────────────────────────────────────────────────────────────────┘
```

#### Detailed Entity Roles
1. **Communication Request (`srv_emlreq`)**:
   The immutable top-level record created when an external client invokes `POST /ws/domail-input-rest/email/send`. The communication ID (`id`) is the definitive reference token used by clients for all subsequent tracking, logging, and status queries. The client may supply `extId` (its own order/transaction UUID) and `sysId` (e.g. `BILLING_CORE`, `ECOMMERCE`).
2. **Processing Run (`srv_procrun`)**:
   Represents a distinct execution pass through the processing and dispatch engine. The initial delivery attempt is always Run 1 (`runid = 1`). Subsequent runs (`runid = 2, 3...`) occur through administrative recovery:
   - **Reprocess (`POST /rs/communication/{id}/reprocess`)**: Re-executes scenario logic and message rendering from the stored request.
   - **Resend (`POST /rs/communication/{id}/resend`)**: Redelivers an already generated message without regenerating content.
3. **Physical Message (`srv_message`)**:
   The concrete message artifact produced by the template engine and Nashorn processing scripts. For standard 1-to-1 emails, exactly one message exists (`num = 1`). For split batch dispatches or multi-channel communications, multiple message numbers are tracked under a single run. The message holds the filesystem path (`mime_path`) to the generated `.eml` payload.
4. **Recipient Address (`srv_address`)**:
   Stores destination addresses associated with a physical message, categorized by `address_type` (`TO`, `CC`, `BCC`). Note that `(id, num, runid, address_type)` is not a unique composite key, as a message can contain multiple recipients per address type (e.g., multiple TO or CC recipients). In blacklist suppression and delivery tracking, the engine evaluates each destination address while treating the primary `TO` recipient as the primary anchor.

#### Template Execution Topology (Main vs. Sub-Communications)

When sending direct emails (`POST /email/send`), DoMail creates a single communication request (`id`). In contrast, template-based dispatches (`POST /email/sendWithTemplate` and `POST /email/sendWithTemplateAdvanced`) establish a parent-child hierarchy returned in `communicationTemplateId`:

```
┌────────────────────────────────────────────────────────────────────────┐
│ Main Communication (mainCommunicationId)                               │
│ - Overarching template processing container                            │
│ - Logs batch parsing, FreeMarker compilation, and global errors       │
│ - Processing: RECEIVED -> COMPLETE (or FAILED)                         │
│ - Delivery State: DELIVERY_NONE                                        │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ 1 to N
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Sub-Communications (subCommunicationId: [id1, id2, ...])               │
│ - Concrete rendered email messages per recipient                       │
│ - Individual SMTP dispatch, delivery tracking, and bounces             │
│ - Processing: DISPATCHING -> DISPATCHED (or BLACKLISTED/FAILED)        │
│ - Delivery State: DELIVERY_UNKNOWN -> CONFIRMED / SEEN / FAILED        │
└────────────────────────────────────────────────────────────────────────┘
```

##### Roles of the Two Communication Tiers:
1. **Parent Batch Container (`mainCommunicationId`)**:
   - Represents the batch execution session.
   - **Centralized Diagnostics Anchor**: If template compilation fails, source data mapping fails, or a runtime error occurs outside of a specific recipient email (e.g. FreeMarker syntax errors, missing template variables, malformed CSV/JSON rows), DoMail logs the error details and stack trace directly on the `mainCommunicationId`.
   - Does not deliver SMTP traffic directly; retains `delivery_state = DELIVERY_NONE`.
2. **Rendered Recipient Messages (`subCommunicationId`)**:
   - Each entry in `subCommunicationId` is a full communication record for one recipient.
   - Tracks individual delivery states (`DELIVERY_UNKNOWN`, `DELIVERY_CONFIRMED`, `DELIVERY_SEEN`, `DELIVERY_FAILED`).
   - Recipient-specific issues (e.g., mailbox full, invalid domain, server blacklist match) attach to the corresponding child ID.

---

### 2.2 The 23-State Lifecycle Model

DoMail tracks communications across **two orthogonal state dimensions** stored on `srv_procrun` and `srv_message`: the internal **Processing State** (`state`) and the external **Delivery State** (`delivery_state`).

```
                  PROCESSING STATE DIMENSION (state)
 ┌──────────┐      ┌────────────┐      ┌──────────┐      ┌─────────────┐      ┌───────────┐
 │ RECEIVED │ ───► │ PROCESSING │ ───► │ COMPLETE │ ───► │ DISPATCHING │ ───► │ DISPATCHED│
 │   (2)    │      │    (8)     │      │   (3)    │      │    (10)     │      │   (11)    │
 └────┬─────┘      └─────┬──────┘      └──────────┘      └──────┬──────┘      └─────┬─────┘
      │                  │                                      │                   │
      ▼                  ▼                                      ▼                   │
 ┌──────────┐      ┌────────────┐                         ┌─────────────┐           │
 │DUPLICATE │      │BLACKLISTED │                         │DISPATCH_ERR │           │
 │   (6)    │      │    (9)     │                         │    (12)     │           │
 └──────────┘      └────────────┘                         └─────────────┘           │
                                                                                    │
 ═══════════════════════════════════════════════════════════════════════════════════╪═══════
                                                                                    │
                  DELIVERY STATE DIMENSION (delivery_state)                         │
                                                                                    ▼
                                      ┌───────────────────────────────────────────────────┐
                                      │               DELIVERY_UNKNOWN (17)               │
                                      │         (MTA accepted transmission 250 OK)        │
                                      └─────────┬───────────────────────────────┬─────────┘
                                                │                               │
                                                ▼ (NDR Bounce via Return-Path)  ▼ (Edge Telemetry Hit)
                                      ┌───────────────────┐           ┌───────────────────┐
                                      │DELIVERY_FAILED(15)│           │DELIVERY_CONFIRMED │
                                      │ (5xx Hard Bounce) │           │       (18)        │
                                      └───────────────────┘           └─────────┬─────────┘
                                                                                │
                                                                                ▼ (Human Click)
                                                                      ┌───────────────────┐
                                                                      │ DELIVERY_SEEN (19)│
                                                                      │(openedByUser=true)│
                                                                      └───────────────────┘
```

#### Processing States (`state`)
Reflects the internal ingestion, script compilation, MIME rendering, and SMTP handoff lifecycle:

| State ID | Enum Constant | Display Name | Client Meaning & Trigger |
|---|---|---|---|
| **2** | `RECEIVED` | *Request received* | Request ingested via REST/SOAP, validated, payload written to filesystem, ActiveMQ message dispatched to `IdRunid` queue. |
| **8** | `PROCESSING` | *Request processing* | Picked up by `domail_mime-proc`. Nashorn script processor is evaluating plugins, assembling MIME parts, and rendering templates. |
| **3** | `COMPLETE` | *Request processed* | MIME generation successful. Signed `.eml` written to disk. Queued for transmission in ActiveMQ sender queue. |
| **4** | `FAILED` | *Error* | Critical processing error during MIME generation (FreeMarker syntax error, missing mandatory template variable, script exception). |
| **6** | `DUPLICATE` | *Duplicate* | Ingestion rejected because the supplied `extId` already exists in `srv_emlreq` and duplicate allowance was not enabled. |
| **7** | `COAR_ARCHIVED` | *Archived in COAR* | Historical payload has been permanently committed to the enterprise COAR/Ixos cold storage archive. |
| **9** | `BLACKLISTED` | *Message blocked* | Recipient address matched an active entry in `srv_black_list`. Rendering halted; message delivery suppressed. |
| **10** | `DISPATCHING` | *Sending* | Picked up by `domail_mail-sender`. Actively negotiating SMTP connection, STARTTLS handshake, or DKIM signing. |
| **11** | `DISPATCHED` | *Sent* | Outbound SMTP transmission successfully completed with `250 OK` acknowledgment from destination mail server. |
| **12** | `DISPATCH_ERROR` | *Sending failure* | SMTP socket timeout, TLS negotiation failure, or destination MTA returned `4xx`/`5xx` rejection during envelope transfer. |
| **13** | `CANCELLED` | *Cancelled* | A scheduled future communication (`send_time > NOW()`) was manually cancelled by an operator prior to dispatch. |

#### Delivery States (`delivery_state`)
Reflects asynchronous post-dispatch delivery feedback, NDR bounce analysis, and recipient engagement:

| State ID | Enum Constant | Display Name | Client Meaning & Trigger |
|---|---|---|---|
| **16** | `DELIVERY_NONE` | *Not sent yet* | Initial baseline state assigned to all messages prior to successful SMTP dispatch. |
| **17** | `DELIVERY_UNKNOWN` | *Delivery unknown* | Message was accepted by destination MTA (`state = 11`), but no delivery receipt, NDR bounce, or tracking hit has occurred. |
| **18** | `DELIVERY_CONFIRMED` | *Delivery confirmed* | Positive delivery confirmation received. Triggered by DSN delivery receipt, tracking pixel open, or automated security scanner hit. |
| **19** | `DELIVERY_SEEN` | *Email seen* | Verified human interaction. Triggered when a human reader clicks a tracked hyperlink (`openedByUser = true`). |
| **15** | `DELIVERY_FAILED` | *Delivery failed* | Message bounced. An asynchronous Non-Delivery Report (NDR) bounce was received by the Return-Path inbox. |
| **20** | `DELIVERY_AMBIGUOUS` | *Delivery ambiguous* | Run-level aggregate state: Occurs in multi-recipient dispatches when some recipients confirmed delivery while others failed. |
| **23** | `DELIVERY_TMP_FAILED` | *Temporary failure* | Ephemeral state recorded in state audit logs during temporary MTA retries (soft bounces); never persisted as final message state. |

#### Run State Aggregation Trigger (`updateReqDeliveryState`)
Individual message states are automatically rolled up to the parent `srv_procrun` record via a PostgreSQL database trigger (`updateReqDeliveryState`):
- **Error Dominance**: If any message under a run experiences a `DISPATCH_ERROR` (12), the run-level state is escalated to `DISPATCH_ERROR` (12) to alert operators.
- **Delivery Rollup**: If all messages are confirmed, the run becomes `DELIVERY_CONFIRMED` (18). If any human clicks occur, the run escalates to `DELIVERY_SEEN` (19). If recipient outcomes diverge (e.g. 1 delivered, 1 bounced), the run becomes `DELIVERY_AMBIGUOUS` (20).
- **Early-Exit Caveat**: The trigger bypasses aggregation updates when a message is still in `DELIVERY_NONE` (16), which may produce a transient delay in run-level status reflection during multi-recipient batch retries.

##### Lifecycle State Transition Diagrams & Error Recovery

When a communication fails or encounters errors, the corrective action depends on where the failure occurred:

```
                     ┌────────────────────────────────────────┐
                     │          RECOVERY WORKFLOWS            │
                     └────────────────────────────────────────┘

    DISPATCH_ERROR (12) / SMTP Temporary Failure
          │
          ▼
    Message already successfully generated?
          ├── YES: Execute Resend (POST /rs/communication/{id}/resend)
          │        - Re-attempts SMTP delivery of the existing prepared MIME message.
          │        - Does NOT regenerate email or re-execute scripts.
          │
    FAILED (4) (Generation, Script, or Template Error)
          │
          ▼
    Fixed template, script, or scenario constants on server?
          ├── YES: Execute Reprocess (POST /rs/communication/{id}/reprocess)
          │        - Re-runs scenario processing scripts and template rendering.
          │        - Generates a fresh MIME message from original stored request data.
          │
    Invalid Original Request Data (Wrong recipient, malformed payload)
          │
          ▼
    Cannot use Resend or Reprocess:
          └── Submit NEW Request (POST /ws/domail-input-rest/email/send)
              - Creates a new communication record with corrected payload.
```

##### Detailed Recovery Rules
1. **Resend (`POST /rs/communication/{id}/resend`)**: Operates strictly on an already generated/prepared email. It attempts outbound delivery again (e.g. following network timeouts or downstream MTA recovery). It cannot fix message generation errors because it does not re-render templates or re-execute scripts.
2. **Reprocess (`POST /rs/communication/{id}/reprocess`)**: Re-evaluates the processing pipeline from the stored request payload. If a scenario script had a bug or a FreeMarker template syntax error was corrected on the server, reprocess regenerates the physical message under a new run iteration (`runid = 2`).
3. **Payload Corrections Require a New Request**: If the intake request itself contained flawed input (e.g. wrong email address, missing required custom fields), neither resend nor reprocess can resolve it, as both operate on the immutable original request data. The calling system must issue a brand new send request.
4. **Blacklist Resolution (`BLACKLISTED = 9`)**: Inspect blacklist status via `domail blacklist check <email>` or `POST /blacklistListRequest`. If the message is critical transactional mail and legally exempt, set `unsubscribe.header.apply = false` or adjust scenario policy; otherwise, respect the recipient's opt-out.

---

### 2.3 Scenarios & Execution Routing

A **Scenario** (`srv_procscenario`) defines the business context, execution pipeline, and policy rules governing a communication. It binds incoming requests to processing scripts, sender profiles, and template definitions.

#### Standard Default Scenarios
DoMail defines three standard baseline scenarios:
1. **`Default_REST` (ID: 1)**: The standard ingestion scenario for REST/SOAP communications (`/ws/domail-input-rest/`). Employs default HTML/text extraction, standard tracklink rewriting, and scenario constant sender fallbacks.
2. **`Default_SMTP` (ID: 2)**: The primary scenario for incoming messages received via the SMTP gateway. Matches incoming MIME streams using Spring Expression Language (SpEL) scenario matching scripts.
3. **`Default_REST_Restricted` (ID: 3)**: Designed for sensitive, confidential, or legally restricted transactional notices. Tracking pixels and marketing links are omitted, and marketing suppression overrides are bypassed.

#### Scenario Matching vs. Processing Scripts
- **Scenario Matching Script (SpEL)**: A lightweight Spring Expression Language (SpEL) expression (e.g. `subject.contains('Invoice')` or `true`) evaluated during inbound SMTP ingestion against standard email attributes (subject, headers, sender, body text, attachments) to dynamically determine which scenario applies to an incoming EML message. Incoming SMTP messages have no predefined scenario or case parameters; SpEL expressions inspect standard email properties. REST and XML requests **do not support** dynamic matching scripts; they must explicitly declare their scenario via the `scenario` parameter.
- **Processing Script (JavaScript)**: In contrast to the SpEL matching expression, the processing script is a full JavaScript file executed inside the script engine to assemble the MIME envelope, bind data models, inject tracking links, and configure attachments using DoMail plugins.

#### Scenario Constants (`srv_scenario_constants`)
To prevent hardcoding operational parameters inside scripts, scenarios configure key-value constants:
- `from.address`, `from.name`: Default sender identity when not overridden by request payload.
- `replyto.address`, `replyto.name`: Return response routing.
- `returnpath.address`: Destination inbox for NDR bounce analysis.
- `smtp.server.id`: Target outbound SMTP relay configuration ID.
- `unsubscribe.header.apply`: Boolean flag controlling whether RFC 8058 unsubscribe headers and marketing blacklists apply (defaults to `true`; must be set to `false` for critical transactional notices).
- `unsubscribe.locale`: Localization language code for unsubscribe confirmation landing pages (`sk_SK`, `en_US`).

#### Scenario Creation Lifecycle & Explicit Activation Mandate
In DoMail's architecture, creating a scenario is a strict **two-phase lifecycle**:
1. **Phase 1: Skeleton Allocation (`PUT /rs/domic/scenario`)**:
   Allocating a scenario requires the name, scenario type (`STANDARD`, `TEMPLATE`, `SMTP`, `REPORT`), and primary script ID. The backend OpenAPI contract (`NewScenario`) deliberately omits an `enabled` flag; **all newly allocated scenarios are created with `enabled = false`**.
   *Rationale*: A newly allocated scenario is unconfigured and incomplete. It lacks verified scenario constants (`from.address`, `returnPath`), template associations, or SpEL matching rules, and cannot safely process outbound email traffic.
2. **Phase 2: Configuration & Explicit Activation (`POST /rs/domic/scenario/{id}`)**:
   Once constants, SpEL expressions, or template bindings are verified, the operator or calling tool must explicitly activate the scenario:
   ```bash
   domail scenario update <id> --enabled
   ```
   **Ingestion Failure Trigger**: If an intake request is dispatched to an inactive scenario via `/ws/domail-input-rest/email/send*`, the ingestion processor rejects the message immediately with:
   ```
   ERROR INPUT_REST: Scenario is not enabled!
   ```
   Tools and CLI scripts MUST warn the user upon scenario creation that explicit activation via `domail scenario update <id> --enabled` is required before dispatching traffic.

---

### 2.4 Processing Scripts & Nashorn Plugin Execution Model

Message rendering (`domail_mime-proc`) executes JavaScript scripts inside a sandboxed **Nashorn engine** via `MimeProcScriptProcessor`.

#### Global Plugin Bindings & Sender Resolution Precedence
Plugins expose fluent global functions directly into the script scope:
- `to()`, `cc()`, `bcc()`: Map recipient structures to MIME headers.
- `subject()`, `text()`, `html()`: Set message content from inline strings or templates.
- `attachment()`: Attach static files, dynamic streams, or generated PDFs.
- `smtpServer.use("POSTMARK")`: Direct outbound dispatch through specific SMTP relay configurations.
- `trackPixel.add()`: Injects the 1x1 tracking pixel into HTML content.
- `trackLink.setAll()` / `trackLink.setByName("cta")`: Rewrites hyperlinks into secure tracking URLs.
- `unsubscribe.add()`: Injects RFC 8058 headers and styled unsubscribe footer blocks.
- `validate.message()`: Enforces MIME structure and syntax integrity before queue handoff.

**Standard Plugin Invocation (`plugin()` Pattern)**:
Each plugin provides a zero-argument or default `plugin()` method (e.g. `qr.qr()`, `trackPixel.trackPixel()`, `trackLink.trackLink()`, `unsubscribe.unsubscribe()`). This method represents standard logic to execute, using default processing rules driven automatically by the configured scenario parameters and constants. Operators only need to invoke explicit lower-level methods when custom overrides are required.

**Sender Address Resolution Precedence**:
When `from()` is invoked without arguments, DoMail resolves the sender identity through a strict 3-tier precedence hierarchy:
1. **Dynamic Request Payload (`additionalContent`)**: Explicit values supplied by the calling client in the REST request.
2. **Scenario Constants (`srv_scenario_constants`)**: Values configured on the scenario (`from.address`, `from.name`).
3. **Global System Defaults (`application.properties`)**: Fallback cluster defaults.

#### Script Consolidation & Anti-Proliferation Strategies
To prevent creating redundant `.js` scripts for every client or department, enterprise integrations follow four parameterization strategies:
1. **Scenario Constant Delegation**: Use generic scripts calling `from();` and `smtpServer();`, allowing `srv_scenario_constants` to provide brand-specific settings per scenario.
2. **Dynamic Request Context (`additionalContent`)**: Pass runtime variables in the REST payload:
   ```json
   "additionalContent": [
     { "key": "brandCode", "value": "VIP_RETAIL" },
     { "key": "costCenter", "value": "CC-9041" }
   ]
   ```
   The script extracts them via `ctx.req.getAdditionalContent().get("brandCode")`.
3. **Header-Based Branching**: Inspect source headers in a single script:
   ```javascript
   if (ctx.req.getHeader().getSysId() === "PORTAL_CZ") {
       from("podpora@firma.cz", "Zákaznická Podpora");
   } else {
       from("podpora@firma.sk", "Zákaznícka Podpora");
   }
   ```
4. **Global Script Constants (`srv_constants_script`)**: Reference shared key-value strings (`const.TERMS_URL`, `const.PRIVACY_POLICY`) directly across scripts without redeployment.

---

### 2.5 Versioned FreeMarker Templates

DoMail integrates an enterprise template engine (`TemplateOpsService`) based on **Apache FreeMarker (2.3.31)**:
- **Version Immobility (`srv_template` & `srv_template_version`)**: Templates maintain complete version histories with author tracking, change descriptions, and draft/published lifecycles. Once published, a version is immutable.
- **Multipart Structure**: A template version encapsulates HTML markup, plaintext fallback, subject line, default sender display name (`address_name`), and optional inline attachment bindings.
- **Data Model Injection**: Templates use standard FreeMarker expressions (`${recipient.name}`, `${order.number}`). Clients provide data models via:
  - JSON payloads (`TemplateDataParserJson`) for nested structures.
  - CSV files (`TemplateDataParserCsv`) for bulk campaign generation.
  - Key-value dictionaries via REST `CreateCommunicationFromTemplateRequest`.

#### Template Dispatch Architecture & Diagnostics

Templates are dispatched through two dedicated Ingestion REST endpoints rather than the Management API:

1. **Simple Key-Value Dispatch (`POST /ws/domail-input-rest/email/sendWithTemplate`)**:
   - Takes a `scenario` name and a list of key-value parameters (`params: [{key: "...", value: "..."}]`).
   - The scenario binds to a specific published template version.
   - Designed for single transactional emails populated with runtime variables (e.g., order confirmations, invoice notices).

2. **Advanced Dataset Batch Dispatch (`POST /ws/domail-input-rest/email/sendWithTemplateAdvanced`)**:
   - Takes a `scenario`, format specifier (`format: "json"` or `"csv"`), and raw structured dataset (`data`).
   - FreeMarker iterates through the rows/objects, instantiating separate messages for each recipient.
   - Designed for batch marketing campaigns, periodic account statements, or bulk notifications.

#### Centralized Diagnostics on `mainCommunicationId`

Both template endpoints return `communicationTemplateId` containing `mainCommunicationId` and `subCommunicationId: []int64`:

```json
{
  "mainCommunicationId": 64,
  "subCommunicationId": [65, 66]
}
```

- **Why a Separate `mainCommunicationId` Exists**:
  During template processing, errors often occur *before* or *independently of* any specific recipient email:
  - FreeMarker syntax or parsing errors in the template definition.
  - Missing mandatory columns or misspelled parameter keys.
  - Malformed CSV/JSON input datasets.
  - Ingestion-level database or storage connectivity failures.

  If these failures occurred without a parent anchor, the client would have no communication ID to query for troubleshooting. DoMail solves this by anchoring all batch-level execution details and exception traces to `mainCommunicationId`.
- **Diagnostics Workflow**:
  - **Check Overall Batch Status**:
    ```bash
    domail comm state <mainCommunicationId>
    domail comm logs <mainCommunicationId>
    ```
    If `state == FAILED`, the logs on `mainCommunicationId` explain the syntax or data-mapping failure.
  - **Check Individual Recipient Delivery**:
    ```bash
    domail comm state <subCommunicationId>
    domail comm logs <subCommunicationId>
    ```
    Reveals whether the rendered message was dispatched, accepted by the destination MTA, or bounced.

#### The Mandatory Data Source Contract (Sample Schema Binding)
In DoMail, a template is **not merely an HTML string with FreeMarker expressions**; it is an executable contract bound to a data source schema (`source: SourceFile`).
- **Placeholder Validation Rule**: FreeMarker syntax validation (`POST /rs/domic/template/{key}/validate`) verifies that every `${variable}` used across `bodyHtml`, `subject`, `send_to`, or `addressName` corresponds to a declared column in `source.columns`.
- **Runtime Dispatch Invariant**: If a template has no `source` schema attached, the ingestion engine (`INPUT_REST`) refuses to process incoming messages at runtime—even if runtime parameters or JSON objects are provided in the send request. It fails immediately with:
  ```
  Error in template validation: Template does not have any source data defined!
  ```
- **3-Step Authoring Lifecycle**:
  1. **Allocate Metadata** (`PUT /rs/domic/template`): Allocates ID and immutable version.
  2. **Upload & Analyze Sample Data** (`POST /rs/domic/templateFile/{key}` & `/analyze`): Ingests sample CSV or JSON, registering column types and orders.
  3. **Bind Markup & Contract** (`POST /rs/domic/template/{key}`): Binds HTML markup, subject, sender display name, and the analyzed `source` schema.

#### Relational Multi-Table Bindings (`additional_tables`)
DoMail templates natively support relational, master-detail data models (e.g. an Invoice master record with multiple line item rows):
- **Auxiliary Connected Tables**: Alongside the primary `source` dataset, templates can bind one or more auxiliary datasets via `additional_tables: []TemplateAdditionalTable`.
- **Foreign Key Matching (`joinColumnPrimary` & `joinColumnTable`)**:
  Each additional table declares:
  - `joinColumnPrimary`: Column name in the primary table (e.g. `invoice_id`).
  - `joinColumnTable`: Foreign key column name in the child table (e.g. `invoice_id`).
- **FreeMarker Template Access**: In FreeMarker markup, child rows are exposed as nested collections bound to each parent record, allowing standard iteration:
  ```html
  <#list items as item>
    <tr>
      <td>${item.description}</td>
      <td>${item.price}</td>
    </tr>
  </#list>
  ```

#### CSV Formatting Invariants & Parser Standards
DoMail's CSV parser (`TemplateDataParserCsv`) is built on **Apache Commons CSV** and enforces strict format expectations:
1. **Header Row Matching**: The first line of any CSV dataset must contain column names matching the FreeMarker `${...}` placeholder names.
2. **Strict RFC 4180 Double-Quote Encapsulation**:
   When using default delimiter `\"`, every token should be enclosed in double quotes (e.g. `"pipik.roman@gmail.com","INV-2026-0042","0.00"`). Unquoted tokens containing hyphens, spaces, periods, or commas will trigger parser crashes:
   ```
   IOException reading next record: java.io.IOException: (line 1) invalid char between encapsulated token and delimiter
   ```
3. **Delimiter & Separator Settings**: `SourceFile` supports standard separators (`Comma`, `Semicolon`, `Tab`) and quote delimiters (`DoubleQuote`, `SingleQuote`, `None`). Tools generating or dispatching CSV datasets must sanitize and ensure uniform RFC 4180 double-quote wrapping.

#### Backend Non-Null Array DTO Invariant
When updating templates (`POST /rs/domic/template/{key}`), the Spring backend DTO (`TemplateDetailUpdate`) contains Lombok `@NonNull` annotations on collections (`additional_tables` and `attachments`).
- **NPE Failure Trigger**: If these fields are omitted or serialized as JSON `null`, Lombok throws `NullPointerException: list is marked non-null but is null`.
- **Mandatory Serialization**: Client SDKs and CLI tools MUST always serialize these fields as non-null empty arrays (`"additional_tables": []`, `"attachments": []`) when no items are present.

---

### 2.6 Dashboard Aggregations & Analytical Principles

The management backend (`domail-rest`) calculates performance metrics and delivery dashboards via `DashboardService`.

#### Send-Date vs. Click-Date Cohort Grouping
Analytics queries (e.g. `view_srv_tl_useropen_counts`) group metrics by `date(req.send_time)`—the date the communication was **sent**, rather than the date a link was clicked.
- **Why this matters to clients**: If an email is sent on Monday and a recipient clicks a tracked link on Thursday, the dashboard increments Monday's cohort engagement metrics. This cohort-based approach allows accurate comparison of campaign effectiveness over time.

#### Tracked Link Opens vs. Unique Email Counts
A common point of distinction when reconciling engagement numbers:
- **Metric Definition**: The dashboard tracks **total opened tracklinks** (`openedByUser = true`), **not** unique email communications.
- **Multiple Links per Message**: If an email contains multiple distinct tracked links (e.g. header logo and body CTA button) and a recipient clicks both, each link is tracked as an independent interaction. The total engagement count reflects the sum of tracked link clicks ($1 + 1 = 2$).

#### Asynchronous Event Ingestion & Aggregation
Delivery status events, bounce notices, and tracklink telemetry hits are ingested into asynchronous event queues. Background services continuously aggregate these events into analytical tables and archive processed events, ensuring real-time dashboard responsiveness without impacting message ingestion throughput.

---

## 3. Tracking, Edge Telemetry & Analytics

### 3.1 Edge Tracking Architecture & DMZ Isolation

To protect the core database and internal services from public internet traffic, DoMail isolates link redirection and pixel tracking into an independent perimeter edge service (`/tp`):
- **Perimeter Deployment**: Runs in the DMZ behind public reverse proxies.
- **Zero Core Database Access**: The edge tracker does not connect directly to the primary PostgreSQL database. It validates links entirely through cryptographic token signatures.
- **Local Append-Only Queue**: Telemetry hits are appended to a lightweight local store logging client IP, User-Agent, and timestamp.
- **Asynchronous Synchronization**: The internal tracking service polls `/tp/entriesAfter?id=<lastId>` over a secured private channel, syncing new hits into the core database.

---

### 3.2 Tracking Pixel Mechanics

1. **Injection**: `TrackPixelPlugin` injects an invisible 1x1 image into the HTML body:
   ```html
   <img src="https://cloud.domail.io/tp/trackLink/?id=5496086-1-1-0-tenant-v2:c2lnbmF0dXJl..." width="1" height="1" border="0" />
   ```
2. **Execution**: When an email client renders images, it issues an HTTP GET request to `/tp/trackLink` with an `id` parameter and no `redirect` target.
3. **Response**: The tracking controller immediately returns an **HTTP 200 OK** containing a static 1x1 transparent PNG (`image/png`, 4-byte ABGR) and logs the event.

---

### 3.3 Multi-Tracklink Assignment & Anchor Parsing

During MIME compilation, the tracking engine parses the HTML markup:
1. Locates all `<a href="...">` anchor tags using regular expressions.
2. Assigns each link an incremental integer `trackLinkNum` ($0, 1, 2, \dots$).
3. Extracts descriptive names from `data-tl-name="cta-button"` attributes, falling back to link context.
4. Registers metadata and rewrites the anchor target to point to the edge tracker:
   ```html
   <a href="https://cloud.domail.io/tp/trackLink?id=5496086-1-1-2-tenant-v2:8f4c2b...&redirect=https%3A%2F%2Fstore.example.com%2Fcart">Complete Order</a>
   ```

---

### 3.4 Cryptographic URL Binding & Open Redirect Defense

#### Token Anatomy: The 6-Part Identifier Tuple
The tracking parameter `id` encodes a 6-part tuple:
```
[reqId]-[emailNum]-[runId]-[trackLinkNum]-[publicId]-[version:signature]
```
Example: `5496086-1-1-2-tenant-v2:8f4c2b7e9a01...`
- `reqId`: Communication Request ID (`5496086`).
- `emailNum`: Physical message index (`1`).
- `runId`: Processing run iteration (`1`).
- `trackLinkNum`: Unique link sequence index within the email (`2`).
- `publicId`: Tenant / deployment cluster identifier (`tenant`).
- `version:signature`: Cryptographic security prefix and hash (`v2:8f4c2b...`).

#### HMAC-SHA256 URL Binding & Tamper Rejection
Legacy tracking links (v1) were vulnerable to Open Redirect attacks (CWE-601), where an attacker could manipulate the `&redirect=` query parameter to redirect victims to malicious sites while appearing under a trusted DoMail domain.

Under the hardened architecture:
1. **Cryptographic Destination URL Binding**: The `v2` signature is computed using **HMAC-SHA256** over the concatenation of the tracking identifier tuple and the raw, unescaped target URL:
   $$\text{Signature} = \text{HMAC-SHA256}_{K}\Big(\text{trackId} + \text{publicId} + \text{rawTargetUrl}\Big)$$
2. **Stateless Edge Verification**: When `/tp/trackLink` receives a request, `TrackPixelController` recomputes the HMAC against the supplied `redirect` parameter using the active secret key.
3. **Tamper Rejection (Zero External Redirects)**: If the target URL has been altered or omitted, verification fails immediately. The server aborts with **HTTP 400 Bad Request** and renders a self-contained security warning page (`invalid_link.html`). Under no circumstances is an unverified redirect executed.

#### Decoupled Key Rotation Lifecycle
Keys are rotated independently between generation and validation nodes:
- **Backend Key Registry (`srv_tl_security_version`)**: Defines keys with `valid_from` timestamps for signing new outgoing links.
- **Edge Key Registry (`tp_security_version`)**: Retains historical keys with `valid_to` expiration timestamps, ensuring that older links in recipient inboxes continue to validate cleanly after a key rotation.

---

### 3.5 Human vs. Automated Bot Detection Heuristics (dm19)

Enterprise mail servers (Microsoft Defender, Google Workspace, Proofpoint, Mimecast) deploy automated security scanners that pre-fetch tracking pixels and follow hyperlinks before delivering messages to user inboxes.

DoMail implements a multi-factor scoring algorithm in `TrackPixelReader.evaluateCallerType` to distinguish scanner bots from legitimate human readers:

```
                        [ INCOMING TRACKLINK / PIXEL HIT ]
                                        │
                                        ▼
                     ┌──────────────────────────────────────┐
                     │ 1. Temporal Delta Check (sent_time)  │
                     │    - Delta < 30 seconds? ──► +3 BOT  │
                     │    - Delta > 30 seconds? ──► +3 USER │
                     └──────────────────┬───────────────────┘
                                        │
                                        ▼
                     ┌──────────────────────────────────────┐
                     │ 2. User-Agent & Device Inspection    │
                     │    - Headless Browser?   ──► +5 BOT  │
                     │    - Missing/Blank Dev?  ──► +4 BOT  │
                     │    - Desktop/Mobile?     ──► Pass    │
                     └──────────────────┬───────────────────┘
                                        │
                                        ▼
                     ┌──────────────────────────────────────┐
                     │ 3. Historical IP Reputation          │
                     │    - Prior User Calls > Bot Calls?   │
                     │      ──► +1 USER                     │
                     │    - Prior Bot Calls > User Calls?   │
                     │      ──► +1 BOT                      │
                     └──────────────────┬───────────────────┘
                                        │
                                        ▼
                   [ Decision: Total BOT Flags > USER Flags? ]
                           ├── YES ──► BOT (DELIVERY_CONFIRMED)
                           └── NO  ──► USER (DELIVERY_SEEN + openedByUser=true)
```

#### Temporal Delta Threshold (30-Second Boundary)
- Hits occurring within 30 seconds of dispatch (`delta < 30s`) receive **+3 BOT flags** (characteristic of immediate automated MTA security pre-scanning).
- Hits occurring after 30 seconds (`delta > 30s`) receive **+3 USER flags** (characteristic of human inbox review).

#### User-Agent & Device Fingerprinting (Notebook Normalization)
- **Headless Browsers**: Evaluated against known headless signatures (`PhantomJS`, `HeadlessChrome`, `Puppeteer`). Matches receive **+5 BOT flags**.
- **Notebook/Laptop Normalization (dm19)**: Early parsing rules incorrectly categorized notebook PCs as device family "Other", triggering bot penalties. The classifier now recognizes "Other" as a standard Desktop indicator. Only completely missing, blank, or null device fields trigger **+4 BOT flags**.
- **Unknown UA/OS**: Blank or unrecognized browser/OS families add **+4 BOT flags**.

#### Historical IP Reputation Profiling
The engine maintains IP reputation records in `srv_tl_caller`. If historical bot calls from an IP exceed human calls, the request receives **+1 BOT flag**; if human calls predominate, it receives **+1 USER flag**.

#### Delivery State Outcomes (`DELIVERY_CONFIRMED` vs `DELIVERY_SEEN`)
- **Classified as BOT**: Delivery state transitions to `DELIVERY_CONFIRMED` (18). The email is verified as delivered to the destination mail server, but `openedByUser` remains `false`.
- **Classified as USER**: If a tracked link (not a pixel) was clicked, delivery state transitions to `DELIVERY_SEEN` (19). The link record in `srv_eml_tl` has `openedByUser` set to `true`, and an event `TRACKLINK_FIRST_OPEN_BY_USER` is posted to `srv_event` for dashboard metrics.

---

## 4. Recipients & Server-Side Blacklist Governance

### 4.1 Recipient Addressing & Multi-Channel Delivery

Recipients are submitted via REST payloads in the `to` array (and optional `cc`, `bcc`):
```json
{
  "to": [
    { "emailAddress": "client@example.com", "name": "Valued Client" }
  ]
}
```
During rendering, addresses are validated against RFC 5322 specifications and written to `srv_address`. The platform supports multi-channel expansion, allowing a communication to target email addresses and MSISDN mobile phone numbers (SMS) simultaneously.

---

### 4.2 Unsubscribe Lifecycle & RFC 8058 Compliance

DoMail implements full compliance with **RFC 8058** (One-Click Unsubscribe) and modern mailbox provider requirements (Google/Yahoo 2024 Sender Guidelines):

```
                            [ RECIPIENT INBOX ]
                                     │
           ┌─────────────────────────┴─────────────────────────┐
           ▼                                                   ▼
[ RFC 8058 One-Click Header ]                       [ Body Unsubscribe Hyperlink ]
List-Unsubscribe: <https://.../tp/unsubscribe>      <a href="https://.../tp/unsubscribe?id=...">
List-Unsubscribe-Post: One-Click                               │
           │                                                   ▼
           ▼ (HTTP POST)                                 (HTTP GET)
[ Automatic Background Action ]                     [ Interactive Landing Page ]
- No user confirmation needed.                      - Scenario vs Global Opt-Out.
- Immediate suppression in srv_black_list.          - Language localization (sk/en).
                                                               │
                                                               ▼ (User submits form)
                                                    [ POST /unsubscribe/confirm ]
                                                               │
                                                               ▼
                                       [ Synchronized to Server Blacklist (UNS) ]
```

#### RFC 8058 One-Click HTTP POST vs Interactive HTTP GET Landing Page
1. **Header Injection**: `UnsubscribePlugin` injects RFC 8058 headers into outgoing messages:
   ```http
   List-Unsubscribe: <https://cloud.domail.io/tp/unsubscribe?id=5496218-1-1-999-tenant-v2:...>
   List-Unsubscribe-Post: List-Unsubscribe=One-Click
   ```
2. **Automated One-Click (HTTP POST)**: When a recipient clicks the native "Unsubscribe" banner in Gmail or Apple Mail, the mail client issues an HTTP `POST` with body `List-Unsubscribe=One-Click`. The server processes this immediately, creating an unsubscription record without displaying a web page.
3. **Anti-Scanner Protection (HTTP GET)**: Because enterprise anti-spam scanners routinely issue HTTP `GET` requests to preview links inside emails, an HTTP `GET` to `/tp/unsubscribe` **never unsubscribes the user**. Instead, it serves an interactive confirmation page (`templates/unsubscribe.html`) prompting the user to choose between:
   - **Scenario Opt-Out**: Stop receiving emails from this specific category (e.g. Weekly Deals).
   - **Global Opt-Out**: Stop receiving all marketing emails from this sender.

#### Proxy-Aware Dynamic Form Actions (dm39)
The confirmation page derives its form submission URL dynamically (`{confirm_action}`) from `HttpServletRequest.getRequestURI()`. This ensures that reverse-proxy path prefixes (such as Docker Swarm test hashes like `/8244fd9e/tp/`) are preserved during submission, preventing 404 errors.

---

### 4.3 Server-Side Blacklist Architecture (`srv_black_list`)

When an unsubscription is confirmed, `BLService` records a suppression entry in `srv_black_list`:
- `email_addr`: Sanitized, lowercase recipient email address.
- `blocked`: `true`.
- `reason`: `"Unsubscribe request"`.
- `reason_code`: `"UNS"` (`DomailConstants.BLACK_LIST_REASON_CODE_UNSUBSCRIBE`).
- `trigger_tl_id`: Foreign key reference to the exact `srv_eml_tl` record that generated the unsubscription (providing an immutable audit trail).
- `scenario_id`: `NULL` for global unsubscriptions; integer scenario ID for scenario-specific unsubscriptions.

#### Querying Blacklist via REST API
Clients and CLI tools inspect blacklist records via `POST /rs/blacklistListRequest`:
```json
{
  "start": 0,
  "limit": 20,
  "filter": {
    "email": "user@example.com",
    "type": "GLOBAL",
    "scenarioId": 124
  }
}
```

---

### 4.4 Rationale: Server-Side Blacklist Retention vs Client Purging

A foundational principle of DoMail is that **unsubscribed recipients must remain on server-side blacklists and must NOT be prematurely purged from client-side recipient lists**.

This architecture satisfies four critical enterprise requirements:

#### 1. Immutable Regulatory Audit Trail (GDPR, CAN-SPAM, ePrivacy)
Under international privacy regulations (GDPR Article 7(1), CAN-SPAM Act, EU ePrivacy Directive), sender organizations must be able to prove **when, how, and through which specific communication** an individual opted out of marketing communications.
- In DoMail, every suppression record in `srv_black_list` is permanently linked via `trigger_tl_id` to the physical message and campaign run.
- If a client prematurely deleted contacts from their local marketing database, the forensic audit trail linking the opt-out event to the source message would be destroyed.

#### 2. Decoupling from Client CRM / ERP Synchronization Loops
In enterprise IT environments, client recipient lists are rarely static; they are periodically synchronized from upstream corporate systems (SAP, Salesforce, Microsoft Dynamics, internal ERPs):
- If an unsubscribe event simply deleted the contact from a local marketing list, the next automated overnight ERP sync would detect the missing record, recreate it, and re-queue the user for marketing dispatches.
- By maintaining suppression permanently on the DoMail server, any future dispatch attempt containing the address is automatically intercepted and suppressed by `BLService.isBlacklisted`, completely immunizing the business against CRM sync race conditions.

#### 3. Critical Transactional Exemptions (`unsubscribe.header.apply = false`, dm39)
Not all communications sent through an enterprise mail gateway are marketing broadcasts:
- Certain messages are **legally mandatory operational notices**: password resets, terms of service changes, invoice receipts, security breach alerts, outage updates.
- Under DoMail's architecture, operational scenarios configure `unsubscribe.header.apply = false`.
- In `BLService.java` (lines 48–58):
  ```java
  if (DomailConstants.BLACK_LIST_REASON_CODE_UNSUBSCRIBE.equals(entry.getReasonCode()) && scenarioId != null) {
      Optional<String> headerApplyOpt = dbService.getScenarioConstantValue(scenarioId, DomailConstants.SCENARIO_PARAM_UNSUBSCRIBE_HEADER_APPLY);
      boolean headerApply = headerApplyOpt.map(Boolean::parseBoolean).orElse(true);
      if (!headerApply) {
          continue; // Bypass global marketing unsubscribe for transactional scenarios!
      }
  }
  ```
- If the recipient had been completely deleted from the client's contact master list, the system could never send them vital account security or billing communications. The server-side suppression architecture ensures recipients opt out of marketing while remaining reachable for critical operational needs.

#### 4. Non-Destructive Batch Ingestion
When a client sends a bulk batch, they do not need to pre-filter and scrub their contact list against an external suppression file. DoMail accepts the raw batch, generates messages, and marks suppressed recipients cleanly as `BLACKLISTED` (9) during MIME rendering without aborting the batch or failing valid recipients.

---

## 5. Multi-Tenant & Private Environments

### 5.1 Deployment Topologies: Public Cloud vs Private Docker Swarm

DoMail operates across two distinct deployment paradigms:

```
┌────────────────────────────────────────────────────────────────────────┐
│ PUBLIC CLUSTER: Multi-Tenant Cloud (cloud.domail.io)                   │
│ - Shared Kubernetes Cluster (dcman, dc1, dc2, dc3, dc4)                │
│ - Traefik Edge Routing: https://[tenant].cloud.domail.io               │
│ - Multi-Tenant Isolation: Per-tenant PostgreSQL, LDAP, Vault secrets   │
└────────────────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────────────────┐
│ SELF-HOSTED / PRIVATE: Dedicated On-Premise / Dev Environments         │
│ - Base URL: http://localhost:8080 or https://domail.internal.corp      │
│ - Ingress Port: Configurable reverse proxy / gateway                   │
│ - Dedicated instances per team, branch, or stage                       │
└────────────────────────────────────────────────────────────────────────┘
```

---

### 5.2 Endpoint Mapping Matrix

The URL structure varies depending on whether the client targets a multi-tenant cloud environment or a self-hosted instance:

| Service | Cloud Multi-Tenant (`[tenant]`) | Self-Hosted / Private Instance |
|---|---|---|
| **Web UI** | `https://[tenant].cloud.domail.io/domail-ui` | `http://[host]:[port]/dui/#/` |
| **REST Management API** | `https://[tenant].cloud.domail.io/rs` | `http://[host]:[port]/dr/domic/` |
| **REST Ingestion API** | `https://[tenant].cloud.domail.io/ws/domail-input-rest` | `http://[host]:[port]/ws/domail-input-rest` |
| **SOAP Ingestion API** | `https://[tenant].cloud.domail.io/ws/domail-input-ws` | `http://[host]:[port]/ws/domail-input-ws` |
| **Tracking Ingress** | `https://[tenant].cloud.domail.io/tp` | `http://[host]:[port]/tp/` |
| **Swagger UI (REST)** | `https://[tenant].cloud.domail.io/rs/swagger-ui.html` | `http://[host]:[port]/dr/domic/swagger-ui.html` |
| **Swagger UI (Ingestion)**| `https://[tenant].cloud.domail.io/ws/swagger-ui.html` | `http://[host]:[port]/ws/swagger-ui.html` |

---

### 5.3 Client Profile Abstraction (`domail-cli`)

To allow operators, automated scripts, and AI agents to switch between targets (e.g. moving between local testing and production monitoring), `domail-cli` implements a **Profile Architecture**:

#### Profile Configuration Schema (`config.json`)
Stored in `$XDG_CONFIG_HOME/domail/config.json` (or `%APPDATA%\domail\config.json`):
```json
{
  "current_profile": "production",
  "profiles": {
    "production": {
      "url": "https://cloud.domail.io",
      "ws_url": "https://cloud.domail.io/ws/domail-input-rest",
      "username": "operator",
      "ws_username": "ws"
    },
    "staging": {
      "url": "http://localhost:8080",
      "ws_url": "http://localhost:8080/ws/domail-input-rest",
      "username": "admin",
      "ws_username": "ws"
    }
  }
}
```

#### Profile Management CLI Commands
- `domail profile list`: Display all configured profiles and highlight the active profile.
- `domail profile show`: Display connection details for the active profile.
- `domail profile switch <name>`: Switch the active context to another named profile.
- `domail profile add <name> --url <url> --ws-url <ws-url>`: Register a new profile target.

---

### 5.4 Two-Tier Credential & Session Security (Zero Plaintext Secrets)

Credentials and JWT session tokens are **never** stored in plaintext inside `config.json`:

```
                    ┌────────────────────────────────────────┐
                    │       CREDENTIAL DISCOVERY TIER        │
                    └────────────────────────────────────────┘
                                         │
                                         ▼
                    ┌────────────────────────────────────────┐
                    │ Tier 1: Native OS Keyring              │
                    │ - Windows Credential Manager (DPAPI)   │
                    │ - macOS Keychain Services              │
                    │ - Linux Secret Service (D-Bus)         │
                    └────────────────────┬───────────────────┘
                                         │ Keyring unavailable?
                                         ▼
                    ┌────────────────────────────────────────┐
                    │ Tier 2: Hardened Filesystem Fallback   │
                    │ - Path: ~/.config/domail/session.json  │
                    │ - Permissions: 0700 dir, 0600 file     │
                    │ - Atomic swap: session.json.tmp.<pid>  │
                    └────────────────────────────────────────┘
```

#### Tier 1: Native OS Keyring Storage
- Evaluated first.
- **Windows**: Windows Credential Manager (`wincred.dll` via pure Go syscalls, DPAPI encrypted).
- **macOS**: Keychain Services.
- **Linux**: Freedesktop Secret Service over D-Bus.
- Scoped per profile: Service name `domail-cli:<profile>`.

#### Tier 2: Hardened POSIX File Fallback (`0700` / `0600`)
- Used when running in headless SSH sessions, container sandboxes, or CI/CD runners where OS Keyrings are unavailable.
- Enforces strict POSIX permissions: directory `0700` (`drwx------`), session file `0600` (`-rw-------`).
- Atomic replacement via temporary swap files (`session.json.tmp.<pid>` $\rightarrow$ `os.Rename`) to prevent file corruption during unexpected termination.

#### Headless Execution & AI Assistant (MCP) Security
When launching the Model Context Protocol server (`domail mcp`), the process runs under the operator's operating system account and inherits access to the OS Keyring. AI assistant configuration files (`claude_desktop_config.json`, `mcp_config.json`) require only the binary path and endpoint, with **zero plaintext secrets** exposed in configuration files or AI prompt transcripts.

---

## 6. Warmup & Delivery Orchestration User Journeys

### 6.1 Deliverability Principles & The Transactional Warmup Strategy

Inbox providers (Google, Microsoft, Yahoo) compute sender reputation based on sending consistency, recipient engagement (open rates, link clicks, replies, folder moves), bounce rates (< 2%), and spam complaint rates (< 0.1%).

#### The Newsletter Trap
Warming up a new domain or IP address using marketing newsletters is a common anti-pattern that damages domain reputation. Marketing broadcasts exhibit lower open rates (15–25%) and higher spam complaint rates. If an un-warmed domain sends marketing blasts, mailbox providers immediately route traffic to the Spam folder.

#### 4-Week Transactional Ramp-Up Schedule
Warmup traffic must mimic high-quality, high-engagement transactional notices (password verifications, security alerts, order confirmations) sent to a controlled, highly engaged seed list:

| Phase | Daily Volume | Target Audience | Required Engagement Behaviors |
|---|---|---|---|
| **Week 1** | 10–20 / day | Controlled internal seed accounts | 100% opened, rescued from Spam to Primary, links clicked, marked as "Not Spam". |
| **Week 2** | 30–50 / day | Seed accounts + trusted partners | Replies sent back to sender, links clicked, zero spam complaints. |
| **Week 3** | 100–200 / day | Seed list + early beta users | Staggered delivery throughout the day (strictly no bulk spikes). |
| **Week 4** | 400–500 / day | Seed list + low-risk transactional | Introduction of live production transactional receipts. |

---

### 6.2 User Journey 1: Automated Warmup Campaign Orchestration via CLI

An external automation runner (e.g. Python script, cron runner, or CI worker) uses `domail-cli` as an automation workhorse:

```
[ External Warmup Script ]
           │
           │ 1. Verify Configuration & Credentials
           ▼
     domail status && domail auth status
           │
           │ 2. Pre-Flight Profile Verification
           ▼
     domail profile switch production
           │
           │ 3. Execute Daily Warmup Batch (Iterate Seed Accounts)
           ▼
     domail email send \
       --to "seed-01@example.com" \
       --subject "Security Notification: Backup Completed" \
       --scenario Default_REST \
       --html-file "./warmup-templates/backup-notice.html" \
       --format json
           │
           │ 4. Extract assigned communication ID: 5496301
           ▼
     sleep 60s (Allow seed robot / human to open & click)
           │
           │ 5. Verify Delivery State
           ▼
     domail email state 5496301 --format json
     --> Checks: state == "DISPATCHED" (11), delivery_state == "DELIVERY_CONFIRMED" (18)
           │
           │ 6. Audit Tracklink Engagement
           ▼
     domail comm tracklinks 5496301 --format json
     --> Verifies: openedByUser == true, callCount >= 1
           │
           │ 7. Query Dashboard Time-Series Metrics
           ▼
     domail dashboard chart --period THIS_DAY --format json
```

#### Step-by-Step CLI Execution Example
```bash
# 1. Verify connection and authenticated session
domail status
domail auth status

# 2. Dispatch transactional warmup email referencing a local HTML template
COMM_JSON=$(domail email send \
  --to "seed-tester@example.com" \
  --subject "Account Security: Verification Code" \
  --scenario Default_REST \
  --html-file "./templates/warmup-verify.html" \
  --tags "warmup,week-1" \
  --format json)

COMM_ID=$(echo $COMM_JSON | jq -r '.id')
echo "Dispatched Communication ID: $COMM_ID"

# 3. Poll delivery state
domail email state $COMM_ID --format json

# 4. Verify human engagement on tracked links
domail comm tracklinks $COMM_ID --format table
```

---

### 6.3 User Journey 2: Multi-Tracklink Distribution & A/B Telemetry Auditing

In marketing campaigns, surveys, transactional notices, or deliverability warming, emails frequently contain multiple actionable links. `domail-cli` enables external automation to dispatch multi-link messages, inspect which links received clicks, and filter automated scanner pre-fetches from confirmed human engagement:

```
┌────────────────────────────────────────────────────────────────────────┐
│ Phase 1: Dynamic Template & Multi-Link Definition                      │
│ - Prepare message with multiple named or tagged links:                 │
│   <a href="https://example.com/survey?res=opt_a"                       │
│      data-tl-name="survey-option-a">Option A</a>                       │
│   <a href="https://example.com/survey?res=opt_b"                       │
│      data-tl-name="survey-option-b">Option B</a>                       │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Phase 2: CLI Batch Dispatch                                            │
│ - Loop dispatches personalized emails to the recipient list:           │
│   domail email send \                                                  │
│     --to "$RECIPIENT_EMAIL" \                                          │
│     --subject "Quarterly Feedback Survey" \                            │
│     --scenario Default_REST \                                          │
│     --html-file "./templates/survey.html" \                            │
│     --tags "survey,q3" \                                               │
│     --format json                                                      │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Phase 3: Live Engagement & Edge Telemetry Ingestion                    │
│ - Recipients click links in emails.                                    │
│ - Edge tracking servers validate cryptographic HMAC-SHA256 signatures  │
│   and record telemetry events.                                         │
│ - Tracking engines evaluate human vs. bot heuristics.                  │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Phase 4: CLI Telemetry & Deliverability Auditing                       │
│ - Audit script inspects engagement across dispatched communications:   │
│   domail comm tracklinks $COMM_ID --format json                        │
│ - Verifies openedByUser == true and evaluates callCount per link name. │
│ - Checks recipient deliverability status:                              │
│   domail blacklist check $RECIPIENT_EMAIL                              │
│ - Retains opted-out recipients on server-side blacklist for audit trail│
│   without destructively deleting CRM records.                          │
└────────────────────────────────────────────────────────────────────────┘
```

#### Key Highlights
1. **Interactive Link Names (`data-tl-name`)**:
   By assigning descriptive names to links (`survey-option-a`, `survey-option-b`), automation parses recipient choices directly through CLI tracklink telemetry queries:
   ```bash
   domail comm tracklinks $COMM_ID --format json
   ```
2. **Server-Side Blacklist Retention**:
   When recipients click unsubscribe or request opt-outs, DoMail records them on the server-side blacklist. External automation verifies status via `domail blacklist check` rather than altering local contact lists, maintaining strict regulatory compliance and audit trails.

