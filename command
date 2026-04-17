go mod init go-rbac-api
go mod tidy

# Core Dependencies
go get github.com/gin-gonic/gin
go get github.com/casbin/casbin/v3
go get github.com/casbin/gorm-adapter/v3
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/golang-jwt/jwt/v5
go get github.com/joho/godotenv
go get golang.org/x/crypto/bcrypt

# Data Initialization
go run seed/seed.go

# Start Server
go run main.go
