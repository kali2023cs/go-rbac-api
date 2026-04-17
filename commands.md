# Role-based Access API Commands

## 1. Setup
go mod tidy

## 2. Seed Initial Tenants & Policies
go run seed/seed.go

## 3. Run Server
go run main.go

## 4. API Testing Flow (Postman/cURL)

### Step 1: Register User
POST /register
{
  "username": "alice",
  "password": "password123",
  "tenant_id": 1
}

### Step 2: Login
POST /login
{
  "username": "alice",
  "password": "password123"
}
-> Save the token

### Step 3: Assign Role (Admin only action)
POST /roles/assign
Headers: Authorization: Bearer <token>
{
  "username": "alice",
  "role": "admin",
  "tenant": "TenantA"
}

### Step 4: Access Resource
GET /documents
Headers: Authorization: Bearer <token>

### Step 5: Check Matrix
GET /matrix
Headers: Authorization: Bearer <token>
