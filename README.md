# 🚀 NotSet GTM MCP Server (Community Edition)

[![License: BSD-3-Clause](https://img.shields.io/badge/License-BSD_3--Clause-blue.svg)](https://opensource.org/licenses/BSD-3-Clause)

The **NotSet GTM MCP Server** is a Model Context Protocol (MCP) gateway that gives your AI Agents (Cursor, Claude Desktop, Windsurf) superpower-level access to **Google Tag Manager**. 

No more clicking through 50 menus to audit a dataLayer or configure tags. Let your AI agent read, write, audit, and orchestrate tracking deployments directly via code.

---

## ⚡ Quick Start

### Option A: Remote server (nothing to install)
If your AI client supports remote MCP servers (Cursor, Claude, Windsurf, Glama, ChatGPT...), point it at the hosted endpoint. You sign in with Google in your browser (OAuth 2.1 with PKCE), so there are no keys to manage.
```text
https://gtm-mcp.notset.es
```

### Option B: Local STDIO with a service account
Runs on your machine and talks to GTM with a Google **service account**. (The MCP specification recommends that stdio servers read credentials from the environment instead of running an OAuth flow, and that is what this does.)

1. Install the binary (needs Go 1.24+), or skip this step and use `npx` in step 3:
   ```bash
   go install github.com/notSet-rawData/gtm-mcp@latest
   ```
   It lands in `$(go env GOPATH)/bin`; make sure that folder is on your `PATH`, or use the absolute path below.
2. In Google Cloud, enable the **Tag Manager API**, create a service account, and download its JSON key. Then add the service account's email as a user of your GTM account or container (Admin → User Management).
3. Add the server to your MCP client:
   ```json
   {
     "mcpServers": {
       "gtm": {
         "command": "gtm-mcp",
         "args": ["-stdio"],
         "env": { "GTM_SA_KEY_FILE": "/absolute/path/to/service-account.json" }
       }
     }
   }
   ```
   No Go toolchain? Use the npm launcher instead (Node 18+). It downloads the release binary for your platform, verifies its SHA-256 checksum against the release's `checksums.txt`, caches it, and runs it:
   ```json
   {
     "mcpServers": {
       "gtm": {
         "command": "npx",
         "args": ["-y", "@notset/gtm-mcp", "-stdio"],
         "env": { "GTM_SA_KEY_FILE": "/absolute/path/to/service-account.json" }
       }
     }
   }
   ```
4. Ask your agent to run `auth_status`. It should report `authenticated: true` with method `service_account`.

Use `GTM_SA_KEY_JSON` to pass the key inline instead of a file, and `GTM_SA_SUBJECT` for domain-wide delegation. Without a key the server still starts, but GTM tools answer "not authenticated" and `auth_status` tells you which variable is missing.

## 🔑 Authentication

| Mode | How it authenticates |
| --- | --- |
| Remote (hosted) | Google OAuth 2.1 with PKCE, in your browser |
| Local `-stdio` | Service account from `GTM_SA_KEY_FILE` or `GTM_SA_KEY_JSON` (optional `GTM_SA_SUBJECT`) |
| Self-hosted HTTP | OAuth: set `BASE_URL`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `JWT_SECRET`. Service-account bearer tokens are also accepted when the `GTM_SA_*` variables and `GTM_ALLOWED_SA_EMAILS` are set |

In self-hosted OAuth mode the server keeps encrypted tokens in `data/gtm-tokens.db`, relative to the working directory; the folder is created on startup.

---

## 🛡️ Community vs Enterprise Pro (Which do you need?)

The Community Edition is permanently free and open source. It contains **full GTM CRUD capabilities** and uses Ephemeral/Volatile memory. When your AI daemon restarts, your session drops to keep your workstation secure.

If you are a serious Data Agency, an Enterprise, or just someone who hates re-authenticating and needs advanced auditing, you might need the **Enterprise Pro** version with **Zero-Trust Encryption at Rest**, **Persistent Sessions**, and **Cross-Auditing**.

| Feature | Community Tier | ✨ Enterprise Pro |
| --- | --- | --- |
| **GTM Capabilities** | Standard CRUD | ✅ Full Access + Blueprint/SDR & Migrations |
| **GA4 Capabilities** | ❌ None | ✅ Full Access |
| **GTM ↔ GA4 Cross-Audit** | ❌ None | ✅ Automated Gap Analysis & Orphan Detection |
| **Property Replication** | ❌ None | ✅ 1-Click Clone GA4 Configurations |
| **Connection Method** | Local STDIO & Remote (Streamable HTTP) | Local, Cloud, & M2M Proxy |
| **Secure Token Storage** | ❌ Volatile ephemeral | ✅ Zero Trust at Rest (AES-256-GCM) |
| **Agent Autonomy** | Good for punctual tasks | Uninterrupted 24/7 background CRONs |
| **Multi-layer Governance**| ❌ None | ✅ Centralized Dashboard (Team Management) |
| **Advanced Audits** | ❌ Basic CRUD | ✅ Journey Simulation, Consent validation, PII detection |
| **Browser Execution** | ❌ None | ✅ Advanced Stealth Cloud Browsers & Local CDP |

**👉 Interested in the Enterprise Pro version?** 
Contact me directly at [raul@measuremesh.io](mailto:raul@measuremesh.io) or [raul.fernandez@notset.es](mailto:raul.fernandez@notset.es) to discuss your needs.

---

## 🎯 Example Prompts for your AI
Once connected, try asking your agent:
- *"Audit my GTM workspace `WS_ID` and tell me if any tags are missing a trigger."*
- *"Create a new Custom HTML tag that fires on all pages, containing a simple console.log."*
- *"Extract all RegEx patterns from the lookup variable `VAR_ID` and format them as a table."*
- *"Delete the workspace `WS_ID`. Yes, I confirm this action."*

---

## 🏎️ Building from Source (For Gophers)

Are you paranoid? Good. You should be. Here is how you build the server yourself instead of trusting a prebuilt binary:

```bash
git clone https://github.com/notSet-rawData/gtm-mcp
cd gtm-mcp
go build -o gtm-mcp .

# Run locally in stdio mode with a service account
GTM_SA_KEY_FILE=/path/to/service-account.json ./gtm-mcp -stdio
```

## 🧠 Capabilities (Tools Ref)
This server acts as a single Gateway (`gtm` tool) to avoid blasting the MCP token limits. Operations are partial updates.

| Resource | Supported Actions |
| --- | --- |
| `workspace` | list, create, status, delete |
| `tag` | list, get, create, update, delete, revert, append_list_entry, remove_list_entry, list_entries |
| `variable` | list, get, create, update, delete, revert, add_lookup_entry, remove_lookup_entry, list_lookup_entries, append_list_entry, remove_list_entry, list_entries |
| `trigger` | list, get, create, update, delete, revert |
| `folder` | list, get, create, update, delete, move, audit, revert |
| `template` | list, get, create, update, delete, import, revert |
| `version` | list, get, create, publish, compare, export, import |
| `gtag_config` | list, get, create, update, delete |

> **Note:** Community template tags use specific numeric IDs. Since advanced metadata discovery (`templates_ref`) is a Pro feature, you may need to provide the exact template IDs manually to your agent when creating custom tags.

---

## 🤝 Contributing
Found a bug? Want to wrap another Google API? PRs are welcome. Just try not to break the `auth` middleware; we like our secrets kept secret.

## 📄 License
BSD 3-Clause License - See the [LICENSE](LICENSE) file for details. No warranty provided.

Originally based on [gtm-mcp-server](https://github.com/paolobietolini/gtm-mcp-server) by Paolo Bietolini (BSD 3-Clause). Substantially refactored and extended by Raúl Fernández Molina / NotSet.
