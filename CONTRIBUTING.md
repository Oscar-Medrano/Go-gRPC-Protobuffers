# 🤝 Guía de Contribución

¡Gracias por tu interés en contribuir a este proyecto! Esta guía te ayudará a empezar.

## 📋 Tabla de Contenidos

- [Código de Conducta](#-código-de-conducta)
- [Cómo Contribuir](#-cómo-contribuir)
- [Configuración del Entorno](#-configuración-del-entorno)
- [Proceso de Desarrollo](#-proceso-de-desarrollo)
- [Estilo de Código](#-estilo-de-código)
- [Testing](#-testing)
- [Documentación](#-documentación)
- [Pull Requests](#-pull-requests)

## 📜 Código de Conducta

Este proyecto adhiere al [Código de Conducta del Contributor Covenant](https://www.contributor-covenant.org/). Al participar, se espera que mantengas este código.

## 🎯 Cómo Contribuir

Hay muchas formas de contribuir:

- 🐛 **Reportar bugs**
- 💡 **Sugerir nuevas funcionalidades**
- 📖 **Mejorar documentación**
- 💻 **Contribuir código**
- 🔍 **Revisar código**

## 🔧 Configuración del Entorno

### Prerrequisitos

```bash
# Instalar Go 1.24+
go version

# Instalar Buf
brew install bufbuild/buf/buf  # macOS
# o
choco install buf              # Windows
# o
go install github.com/bufbuild/buf/cmd/buf@latest  # Desde fuente

# Instalar Docker y Docker Compose
docker --version
docker-compose --version
```

### Setup del Proyecto

```bash
# 1. Fork del repositorio en GitHub
# 2. Clonar tu fork
git clone https://github.com/TU_USUARIO/go-grpc-protobuffers.git
cd go-grpc-protobuffers

# 3. Agregar upstream como remote
git remote add upstream https://github.com/original-owner/go-grpc-protobuffers.git

# 4. Instalar dependencias
go mod tidy

# 5. Levantar base de datos
docker-compose up -d

# 6. Generar código desde proto files
buf generate
```

## 🔄 Proceso de Desarrollo

### Rama Principal

```bash
# Crear rama desde main
git checkout main
git pull upstream main
git checkout -b feature/mi-nueva-funcionalidad
```

### Commits Convencionales

Seguimos [Conventional Commits](https://www.conventionalcommits.org/):

```bash
# Funcionalidades
git commit -m "feat: agregar nuevo endpoint para estudiantes"

# Bug fixes
git commit -m "fix: corregir validación de edad en StudentService"

# Documentación
git commit -m "docs: actualizar README con nuevos ejemplos"

# Refactoring
git commit -m "refactor: optimizar consultas a base de datos"

# Tests
git commit -m "test: agregar tests para StudentService"
```

## 📝 Estilo de Código

### Go Guidelines

- Usa `gofmt` para formateo: `gofmt -w .`
- Sigue [Effective Go](https://golang.org/doc/effective_go.html)
- Nombres descriptivos y en inglés
- Comments para funciones exportadas
- Error handling con `if err != nil`

### Ejemplo de Código

```go
// GetStudent obtiene un estudiante por su ID
func (s *StudentService) GetStudent(ctx context.Context, req *pb.GetStudentRequest) (*pb.GetStudentResponse, error) {
    student, err := s.repository.GetByID(ctx, req.GetId())
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "estudiante no encontrado: %v", err)
    }
    
    return &pb.GetStudentResponse{
        Student: student.ToProto(),
    }, nil
}
```

### Protocol Buffers

- Usar snake_case para nombres de campos
- Números de campo únicos y permanentes
- Comentarios para documentación
- Validar con `buf lint`

```protobuf
// Student representa un estudiante en el sistema
message Student {
    string id = 1;    // Identificador único del estudiante
    string name = 2;  // Nombre completo del estudiante  
    int32 age = 3;    // Edad del estudiante
}
```

## 🧪 Testing

### Ejecutar Tests

```bash
# Todos los tests
go test ./...

# Con coverage
go test -cover ./...

# Tests específicos
go test ./server/ -v
go test ./client/ -v

# Tests de integración
go test ./... -tags=integration
```

### Escribir Tests

```go
func TestStudentService_GetStudent(t *testing.T) {
    // Arrange
    mockRepo := new(MockRepository)
    service := NewStudentService(mockRepo)
    
    // Act
    response, err := service.GetStudent(context.Background(), &pb.GetStudentRequest{
        Id: "test-id",
    })
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, response.Student)
    assert.Equal(t, "test-id", response.Student.GetId())
}
```

### Test Coverage

- Mantener coverage > 80%
- Tests para casos edge
- Tests para manejo de errores
- Mocks para dependencias externas

## 📚 Documentación

### Actualizar README

Si agregas nuevas funcionalidades:

- Actualizar sección de características
- Agregar ejemplos de uso
- Documentar nuevos endpoints
- Actualizar arquitectura diagram

### Comments en Código

```go
// StudentService maneja operaciones CRUD para estudiantes
type StudentService struct {
    repository Repository // Repositorio de datos
}

// NewStudentService crea una nueva instancia del servicio
func NewStudentService(repo Repository) *StudentService {
    return &StudentService{repository: repo}
}
```

## 📤 Pull Requests

### Antes de PR

```bash
# Formatear código
gofmt -w .

# Linter
go vet ./...

# Tests
go test ./...

# Generar proto files (si es necesario)
buf generate

# Commit de cambios
git add .
git commit -m "feat: mi nueva funcionalidad"
```

### Template de PR

```markdown
## 📝 Descripción
Breve descripción de los cambios

## 🧪 Testing
- [ ] Tests unitarios
- [ ] Tests de integración  
- [ ] Manual testing

## 📸 Screenshots (si aplica)
Agregar screenshots para cambios UI

## 🚀 Deploy
Instrucciones para deploy (si aplica)
```

### Revisión de PR

- [ ] Código sigue style guidelines
- [ ] Tests incluidos y pasando
- [ ] Documentación actualizada
- [ ] Commits descriptivos
- [ ] Sin archivos innecesarios en .gitignore

## 🐛 Reportar Bugs

Usa el template de issue para bugs:

```markdown
**Describe el bug**
Descripción clara del bug

**Para Reproducir**
Pasos para reproducir:
1. Ir a '...'
2. Click en '....'
3. Scroll hasta '....'
4. Ver error

**Comportamiento Esperado**
Descripción de lo que esperabas que pasara

**Screenshots**
Si aplica, agregar screenshots

**Entorno:**
 - OS: [e.g. macOS 12.0]
 - Go Version: [e.g. 1.24.3]
 - Browser: [e.g. chrome, safari]
```

## 💡 Sugerir Features

Template para feature requests:

```markdown
**¿Tu feature request está relacionado con un problema?**
Descripción clara

**Describe la solución que te gustaría**
Descripción clara de lo que quieres que pase

**Describe las alternativas que consideraste**
Descripción de soluciones o features alternativas

**Entorno:**
 - OS: [e.g. macOS 12.0]
 - Go Version: [e.g. 1.24.3]
```

## 🎉 Reconocimiento

Contribuidores destacados serán mencionados en:
- README del proyecto
- Releases notes
- GitHub contributors page

## ❓ ¿Necesitas Ayuda?

- 💬 GitHub Discussions para preguntas generales
- 🐛 Issues para bugs específicos
- 📧 Email para contacto directo

¡Gracias por hacer este proyecto mejor! 🚀