project structure

auth-service/
├── main.go
└── internal/
    └── domain/
        └── auth/
            ├── handler/
            │   └── auth_handler.go
            ├── service/
            │   └── auth_service.go
            ├── repository/
            │   └── auth_repository.go
            ├── model/
            │   ├── user.go
            │   ├── role.go
            │   └── token.go
            ├── dto/
            │   ├── login_request.go
            │   └── register_request.go
            └── middleware/
                └── jwt.go


