# Poseidon — Storage Agnóstico para Athena CMS

**Agnostic storage library** com suporte a múltiplos backends (Filesystem, S3, Azure, R2, GCloud). Implementa interface uniforme sem acoplamento a provedores específicos.

## Problema

Sistemas modernos precisam de armazenamento flexível:
- Desenvolvimento local (filesystem)
- Produção em nuvem (S3, Azure, GCloud, R2)
- Troca de provedores sem refatorar código

**Poseidon resolve isso** com interface agnóstica + padrão de injeção de dependência.

## Recursos

✅ **Interface Agnóstica** — Mesma API para qualquer backend  
✅ **Upload/Download/Delete** — Operações fundamentais com streaming I/O  
✅ **Listagem e Metadata** — Consulta sem carregar arquivo inteiro  
✅ **Cópia/Move** — Operações eficientes (no-copy se possível)  
✅ **URLs Presigned** — Acesso temporário com expiração  
✅ **Validação de Paths** — Prevenção de traversal attacks  
✅ **Cache de Metadata** — TTL configurável  
✅ **Max File Size** — Proteção contra uploads maliciosos  
✅ **Contexto e Timeouts** — Context-aware para todos os I/O  

## Uso Rápido

### Setup Básico (Filesystem)

```go
package main

import (
    "context"
    "bytes"
    "github.com/olympkusai/poseidon"
)

// Implementar Storage interface com filesystem
type FilesystemStorage struct {
    basePath string
}

func (f *FilesystemStorage) Upload(ctx context.Context, path string, data io.Reader, size int64, meta poseidon.FileMetadata) error {
    // implementação
}

// ... outros métodos da interface

func main() {
    fs := &FilesystemStorage{basePath: "./storage"}
    svc := poseidon.New(fs)
    
    // Upload
    result, err := svc.Upload(context.Background(), "docs/file.pdf", data, size, poseidon.FileMetadata{
        ContentType: "application/pdf",
    })
    
    // Download
    reader, err := svc.Download(context.Background(), "docs/file.pdf")
    defer reader.Close()
    
    // Delete
    err = svc.Delete(context.Background(), "docs/file.pdf")
    
    // URL presigned com expiração
    url, err := svc.URL(context.Background(), "docs/file.pdf", 24*time.Hour)
}
```

### Setup AWS S3

```go
import "github.com/aws/aws-sdk-go-v2/aws"
import "github.com/aws/aws-sdk-go-v2/service/s3"

type S3Storage struct {
    client *s3.Client
    bucket string
}

func (s *S3Storage) Upload(ctx context.Context, path string, data io.Reader, size int64, meta poseidon.FileMetadata) error {
    _, err := s.client.PutObject(ctx, &s3.PutObjectInput{
        Bucket:      aws.String(s.bucket),
        Key:         aws.String(path),
        Body:        data,
        ContentType: aws.String(meta.ContentType),
        Metadata:    meta.UserMeta,
    })
    return err
}

// ... outros métodos
```

Veja `store_example.go` para implementações completas (Filesystem, S3, Azure, GCloud, R2).

## Interface Storage

```go
type Storage interface {
    Upload(ctx context.Context, path string, data io.Reader, size int64, metadata FileMetadata) error
    Download(ctx context.Context, path string) (io.ReadCloser, error)
    Delete(ctx context.Context, path string) error
    List(ctx context.Context, prefix string) ([]FileInfo, error)
    Exists(ctx context.Context, path string) (bool, error)
    GetMetadata(ctx context.Context, path string) (*FileInfo, error)
    Move(ctx context.Context, source, dest string) error
    Copy(ctx context.Context, source, dest string) error
    URL(ctx context.Context, path string, expiration time.Duration) (string, error)
}
```

## Comparação de Backends

| Feature | Filesystem | S3 | Azure | GCloud | R2 |
|---------|-----------|----|----|--------|-----|
| Dev/Local | ✅ | ❌ | ❌ | ❌ | ❌ |
| Presigned URLs | ✅ | ✅ | ✅ | ✅ | ✅ |
| Versionamento | ❌ | ✅ | ✅ | ✅ | ✅ |
| Multipart Upload | ✅ | ✅ | ✅ | ✅ | ✅ |
| Criptografia | ✅ | ✅ | ✅ | ✅ | ✅ |
| Custo | Infra | $$ | $$ | $$ | $ |

## Casos de Uso Reais

### 1. SaaS Multi-Tenant

```go
// Upload de arquivo do usuário
file := req.FormFile("document")
result, err := storageService.Upload(ctx, 
    fmt.Sprintf("tenants/%d/documents/%s", tenantID, filename),
    file,
    size,
    poseidon.FileMetadata{ContentType: contentType})

// URL com expiração de 1 hora
url, _ := storageService.URL(ctx, path, time.Hour)
```

### 2. Pipeline de Processamento de Imagens

```go
// 1. Upload original
_, err := storage.Upload(ctx, "images/original/photo.jpg", originalData, origSize, meta)

// 2. Processar (resize, compress)
processed := processImage(originalData)

// 3. Salvar versões
storage.Upload(ctx, "images/thumbs/photo.jpg", thumbData, thumbSize, meta)
storage.Upload(ctx, "images/optimized/photo.jpg", optimized, optSize, meta)

// 4. Listar todas as versões
files, _ := storage.List(ctx, "images/")
```

### 3. Backup Automático

```go
// Monitorar mudanças e fazer backup
timer := time.NewTicker(6 * time.Hour)
for range timer.C {
    files, err := storage.List(ctx, "")
    for _, file := range files {
        timestamp := time.Now().Format("2006-01-02")
        storage.Copy(ctx, 
            file.Path,
            fmt.Sprintf("backups/%s/%s", timestamp, file.Path))
    }
}
```

### 4. CDN com Presigned URLs

```go
// Gerar URL para download seguro
url, err := storage.URL(ctx, "videos/movie.mp4", 24*time.Hour)

// Usuário acessa URL por até 24h
// Após expiração, URL não funciona mais
```

## API Completa

### Upload

```go
result, err := service.Upload(ctx context.Context, 
    path string,
    data io.Reader,
    size int64,
    metadata FileMetadata) (*UploadResult, error)
```

**Limites:**
- Path: validado contra traversal attacks
- Size: verificado contra MaxFileSize configurado
- Context: respeita timeouts (para S3, Azure, etc)

### Download

```go
reader, err := service.Download(ctx context.Context,
    path string) (io.ReadCloser, error)

defer reader.Close()
buf, _ := io.ReadAll(reader)
```

### Delete

```go
err := service.Delete(ctx context.Context, path string) error
```

### List

```go
files, err := service.List(ctx context.Context,
    prefix string) ([]FileInfo, error)

for _, file := range files {
    fmt.Println(file.Path, file.Size, file.ContentType)
}
```

### GetMetadata

```go
info, err := service.GetMetadata(ctx context.Context,
    path string) (*FileInfo, error)

fmt.Println(info.Size, info.ContentType, info.CreatedAt)
```

### Move

```go
err := service.Move(ctx context.Context,
    source string,
    dest string) error
```

### Copy

```go
err := service.Copy(ctx context.Context,
    source string,
    dest string) error
```

### URL (Presigned)

```go
url, err := service.URL(ctx context.Context,
    path string,
    expiration time.Duration) (string, error)
```

## Configuração

### MaxFileSize

```go
svc := poseidon.New(storage)
svc.SetMaxFileSize(1 * 1024 * 1024 * 1024) // 1GB
```

### Cache TTL

```go
svc.SetCacheTTL(10 * time.Minute) // Default: 5 min
```

## Segurança

### Path Traversal Prevention

```go
// Rejeitado: "../../etc/passwd"
// Rejeitado: "/absolute/path"
// Rejeitado: ""
// Aceito: "documents/file.pdf"

// Validação automática em todos os métodos
```

### File Size Validation

```go
// Rejeita uploads maiores que MaxFileSize
// Prevenção contra DoS por upload massivo
```

### Context Timeouts

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

reader, err := service.Download(ctx, "large-file.zip")
// Timeout automático após 30s
```

## Best Practices

1. **Streaming I/O** — Nunca buffer arquivos inteiros em memória
2. **Context Timeouts** — Sempre passar context com timeout
3. **Error Handling** — StorageError encapsula operação + path
4. **Metadata** — Armazenar ContentType, UserMeta para auditoria
5. **URLs Presigned** — Expiração curta (1-24h) por padrão
6. **Cleanup Policy** — Implementar TTL para arquivos temporários
7. **Monitoring** — Log upload/download sizes, latências, falhas
8. **Backup** — S3 versioning ou copy automático para backup

## Testes

```bash
cd poseidon
go test -v ./...
```

**Cobertura:**
- ✅ Upload/Download/Delete básicos
- ✅ Path validation e security
- ✅ MaxFileSize enforcement
- ✅ List com prefix filtering
- ✅ Move/Copy operações
- ✅ Metadata caching
- ✅ URL generation

## Deployment Checklist

**Local (Filesystem):**
- [ ] Criar diretório base com permissões write
- [ ] Configurar backup automático
- [ ] Monitorar disk usage
- [ ] Implementar cleanup de arquivos antigos

**S3 (AWS):**
- [ ] Criar IAM user com permissões S3 apenas
- [ ] Habilitar versioning no bucket
- [ ] Configurar lifecycle policy (archive/delete após dias)
- [ ] Habilitar server-side encryption
- [ ] Configurar CloudFront para distribuição
- [ ] Monitorar custos (egress charges)

**Azure Blob:**
- [ ] Configurar managed identity (production)
- [ ] Habilitar blob versioning
- [ ] Setup lifecycle management
- [ ] Configure CORS se necessário

**GCloud Storage:**
- [ ] Service account com Cloud Storage permissions
- [ ] Lifecycle policies para cost management
- [ ] CDN Cache integration
- [ ] Audit logging

**Geral:**
- [ ] Testar Upload/Download workflows end-to-end
- [ ] Validar max file size limits
- [ ] Teste com context timeout
- [ ] Verificar error handling de backend indisponível
- [ ] Load test com uploads concorrentes
- [ ] Monitorar latências de operação
- [ ] Documentar procedure de recovery
- [ ] Backup strategy definida

## License

MIT - Parte do Athena CMS
