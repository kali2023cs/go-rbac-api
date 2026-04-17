# 🚀 Role-based Access API (RBAC/ABAC): The Ultimate Developer Guide

Welcome to the **Role-based Access API** project! This repository demonstrates how to build a production-grade, multi-tenant authorization system using Go. It moves beyond simple "if user == admin" checks and implements a robust **Policy-based Authorization** engine.

---

## 🏗️ Integrated Technologies & Architecture

-   **Casbin**: A powerful and efficient open-source access control library. It supports various access control models (RBAC, ABAC, ACL).
-   **Multi-tenant Design (Domains)**: Every user and resource belongs to a `Tenant`. Casbin "Domains" ensure that an admin in *Tenant A* cannot manage resources in *Tenant B*.
-   **JWT Authentication**: Secure stateless authentication. The JWT carries `user_id`, `username`, and `tenant_id` claims.
-   **GORM + PostgreSQL**: Used for both application data (Users, Tenants, Documents) and as a persistent adapter for Casbin policies.
-   **Middleware-based Authorization**:
    -   **AuthMiddleware**: Authenticates the user and extracts tenant info.
    -   **AuthorizeMiddleware**: Interacts with the Casbin Enforcer to check permissions *before* reaching the handler.
-   **Dynamic Policy Management**: API endpoints to add/remove policies and assign roles without restarting the server.

---

## 🔄 The Full Flow: Step-by-Step Logic

### 1. Registration & Login
-   **Logic**:
    1.  User registers with a `TenantID`.
    2.  User logs in and receives a JWT containing their **Tenant Name** (Casbin Domain).
    3.  This token is used for all subsequent requests.

### 2. Role Assignment (`POST /roles/assign`)
-   **Logic**:
    1.  The Casbin `g` (Grouping) policy is updated: `g(user, role, tenant)`.
    2.  Example: `alice` is assigned `admin` in `TenantA`.

### 3. Permission Definition (`POST /policies`)
-   **Logic**:
    1.  The Casbin `p` (Policy) is defined: `p(role, tenant, resource, action)`.
    2.  Example: `admin` in `TenantA` can `write` on `doc`.

### 4. Resource Access (`GET /documents`)
-   **Logic**:
    1.  **Auth Middleware**: Identifies user as `alice` in `TenantA`.
    2.  **Authorize Middleware**: Calls `Enforcer.Enforce("alice", "TenantA", "doc", "read")`.
    3.  **Casbin Engine**: Checks if `alice` inherits the `admin` role and if `admin` has `read` access.
    4.  **Handler**: Only executes if Casbin returns `true`.

---

## 🎓 Go Backend Interview Questions (Authorization)

### 🟢 Level 1: Core Concepts
1.  **What is the difference between RBAC and ABAC?**
    *   *Answer:* **RBAC** (Role-Based) grants access based on a user's role (e.g., Admin). **ABAC** (Attribute-Based) grants access based on attributes of the user, resource, or environment (e.g., "Only owners can edit" or "No access after 5 PM").
2.  **What is Multi-tenancy and why is it complex for authorization?**
    *   *Answer:* It's an architecture where one instance of an app serves multiple customers (tenants). It's complex because you must ensure "Data Isolation"—a user can have a role in one tenant but should have zero permissions in another.

### 🟡 Level 2: Implementation (Casbin)
3.  **How does Casbin's "Domain" feature support multi-tenancy?**
    *   *Answer:* Casbin allows policies to be scoped to a domain. The matcher `g(r.sub, p.sub, r.dom)` ensures roles are only valid within the specified tenant domain.
4.  **Why use an external library like Casbin instead of hardcoded `if-else`?**
    *   *Answer:* It follows the **"Externalized Authorization"** pattern. You can change permissions (Policy) without changing the code (Logic). It also simplifies complex inheritance (e.g., Editor inherits Viewer permissions).

### 🔴 Level 3: Advanced Security
5.  **How do you prevent a user from spoofing their Tenant ID?**
    *   *Answer:* The `TenantID` and `TenantName` are stored in the signed **JWT**. Since the secret is only known to the server, the user cannot modify these claims without invalidating the token.
6.  **Explain the Middleware execution order in this project.**
    *   *Answer:* `AuthMiddleware` must run first to identify the user and tenant. `AuthorizeMiddleware` runs second, using the context values provided by the first middleware to consult Casbin.

---

## 🛠️ Project Checklist
- [x] Multi-tenant Data Schema (Tenants/Users/Docs).
- [x] JWT Authentication with Tenant claims.
- [x] Casbin Policy Persistence (GORM Adapter).
- [x] Role Inheritance (g definition).
- [x] Dynamic Policy Management Endpoints.
- [x] Permission Matrix Visualization.
