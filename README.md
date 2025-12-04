# 🚀 Proyecto Go gRPC con Protocol Buffers

> Sistema distribuido construido con Go, gRPC y Protocol Buffers para comunicación eficiente entre servicios

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![gRPC](https://img.shields.io/badge/gRPC-Web-28A0F0?style=for-the-badge&logo=grpc)](https://grpc.io/)
[![Docker](https://img.shields.io/badge/Docker-Supported-2496ED?style=for-the-badge&logo=docker)](https://www.docker.com/)
[![Protocol Buffers](https://img.shields.io/badge/Protocol%20Buffers-3.0+-FF6B35?style=for-the-badge&logo=protocol-buffers)](https://protobuf.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-10.3+-336791?style=for-the-badge&logo=postgresql)](https://www.postgresql.org/)

## ✨ Características

- ⚡ **Alto rendimiento** con gRPC y Protocol Buffers
- 🏗️ **Arquitectura microservicios** escalable
- 🗄️ **Base de datos PostgreSQL** con Docker
- 🔧 **Herramientas modernas** de desarrollo (buf, Go modules)
- 📦 **Estructura modular** y mantenible
- 🎯 **Enfoque educativo** para aprender gRPC

## 🏛️ Arquitectura del Proyecto

```
📁 Go GRPC Protobuffers/
├── 📂 proto/                    # 📋 Protocol Buffer definitions
│   ├── 📂 student/v1/           # 🎓 Student service proto files
│   │   ├── student.proto        #   Definición del servicio Student
│   │   ├── student.pb.go        #   Código generado por buf
│   │   └── student_grpc.pb.go   #   Client/Server interfaces
│   └── 📂 testpb/v1/            # 🧪 Test service proto files
├── 📂 client/                   # 🎮 gRPC client applications
├── 📂 server/                   # 🖥️ Main server implementation
├── 📂 server-student/           # 🎓 Student microservice
├── 📂 server-test/              # 🧪 Test microservice
├── 📂 repository/               # 💾 Data access layer
├── 📂 models/                   # 📊 Data models
├── 📂 database/                 # 🗄️ Database configuration & migrations
│   ├── Dockerfile               #   Configuración PostgreSQL
│   └── up.sql                   #   Scripts de inicialización
├── 📄 buf.gen.yaml              # ⚙️ Buf configuration
├── 📄 buf.yaml                  # ⚙️ Buf settings
├── 📄 go.mod                    # 📦 Go modules
└── 📄 go.sum                    # 🔐 Dependency checksums
```

## 🚀 Inicio Rápido

### Prerrequisitos

- **Go 1.24+**
- **Docker y Docker Compose**
- **Buf** (Protocol Buffer compiler)
- **Git**

### Instalación

```bash
# 1. Clonar el repositorio
git clone https://github.com/TU_USUARIO/TU_REPO.git
cd TU_REPO

# 2. Instalar dependencias Go
go mod tidy

# 3. Levantar base de datos PostgreSQL
docker-compose up -d

# 4. Generar código desde proto files
buf generate

# 5. Compilar servicios
go build -o server-student/server-student server-student/main.go
go build -o server-test/server-test server-test/main.go

# 6. Ejecutar servicios (en terminales separados)
# Terminal 1: Servidor principal
go run server/server.go

# Terminal 2: Microservicio Student
go run server-student/main.go

# Terminal 3: Microservicio Test
go run server-test/main.go

# Terminal 4: Cliente
go run client/main.go
```

### 🐳 Usando Docker Compose

```bash
# Ejecutar solo la base de datos
docker-compose up database -d

# Ver logs de la base de datos
docker-compose logs database

# Parar servicios
docker-compose down
```

## 📚 Servicios Disponibles

### 🎓 Student Service
- **Propósito**: Gestión completa de estudiantes
- **Endpoints gRPC**:
  - `GetStudent(string id) -> Student` - Obtener estudiante por ID
  - `SetStudent(Student) -> string` - Crear/actualizar estudiante
- **Características**:
  - Validación de datos
  - Manejo de errores
  - Integración con PostgreSQL

### 🧪 Test Service  
- **Propósito**: Sistema de pruebas y evaluación
- **Funcionalidades**:
  - CRUD de pruebas
  - Scoring y evaluación
  - Integración con estudiantes
- **Beneficios**:
  - Arquitectura escalable
  - Comunicación eficiente

## 🛠️ Herramientas de Desarrollo

| Herramienta | Propósito | Comando |
|-------------|-----------|---------|
| **buf** | Protocol Buffer compiler | `buf generate` |
| **Docker** | Containerización de BD | `docker-compose up` |
| **PostgreSQL** | Base de datos principal | Puerto 5432 |
| **Go Modules** | Gestión de dependencias | `go mod tidy` |
| **go build** | Compilación binarios | `go build -o output file.go` |

## 📖 Documentación API

### Student Service RPC

```protobuf
service StudentService {
    rpc GetStudent(GetStudentRequest) returns (GetStudentResponse);
    rpc SetStudent(SetStudentRequest) returns (SetStudentResponse);
}

message Student {
    string id = 1;
    string name = 2;
    int32 age = 3;
}
```

### Ejemplo de Uso Cliente

```go
conn, err := grpc.Dial("localhost:8080", grpc.WithInsecure())
if err != nil {
    log.Fatalf("Failed to connect: %v", err)
}
defer conn.Close()

client := pb.NewStudentServiceClient(conn)
response, err := client.GetStudent(ctx, &pb.GetStudentRequest{Id: "1"})
```

## 🧪 Testing

```bash
# Ejecutar tests unitarios
go test ./...

# Ejecutar con coverage
go test -cover ./...

# Tests específicos
go test ./server/ -v
go test ./client/ -v
```

## 🚀 Deployment

### Desarrollo Local
```bash
# Modo desarrollo con hot reload
air  # (requiere instalación de air)
```

### Producción
```bash
# Build para producción
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main server/server.go

# Ejecutar en Docker
docker build -t grpc-proto .
docker run -p 8080:8080 grpc-proto
```

## 🤝 Contribuir

1. Fork el proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

### Guía de Contribución

- 📝 Sigue el estilo de código Go
- 🧪 Incluye tests para nuevas funcionalidades
- 📖 Actualiza documentación según sea necesario
- 🔍 Ejecuta `go fmt` antes de commit

## 📝 Licencia

Este proyecto está bajo la Licencia MIT - ver el archivo [LICENSE](LICENSE) para más detalles.

## 👨‍💻 Autor

**Oscar Medrano**
- 🔗 LinkedIn: [Tu LinkedIn](https://linkedin.com/in/tu-perfil)
- 🐙 GitHub: [@tu-usuario](https://github.com/tu-usuario)
- 📧 Email: tu.email@ejemplo.com

## 🙏 Agradecimientos

- [Go Team](https://golang.org/) por el excelente lenguaje
- [gRPC](https://grpc.io/) por el framework de RPC
- [Protocol Buffers](https://protobuf.dev/) por la serialización eficiente
- [Buf](https://buf.build/) por las herramientas modernas de protobuf

---

⭐ **Si este proyecto te resulta útil, ¡dale una estrella en GitHub!**

🔄 **Última actualización**: Diciembre 2024