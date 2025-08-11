Uno is a simple REST API service for rendering HTML to PDF using [wkhtmltopdf](https://wkhtmltopdf.org/) via Go. It supports synchronous and queued PDF generation, and serves generated files via static endpoints.

## Features

- **HTML to PDF conversion** using wkhtmltopdf
- **REST API** for PDF generation
- **Queue system** for handling multiple requests
- **Static file serving** for generated PDFs
- **Dockerized** for easy deployment

## API Endpoints

### Health Check

```http
GET /healthz
```

Returns `"ok"` if the service is running.

### Render PDF

```http
POST /v1/pdf
Content-Type: application/json

{
  "filename": "yourfile.pdf", // optional, auto-generated if omitted
  "html": "<html>...</html>"  // required
}
```

- If the worker is idle, renders synchronously.
- If busy, request is queued.

**Response:**

```json
{
  "status": "success" | "queue" | "failed",
  "queue": 0, // position in queue, 0 if rendered immediately
  "url": "/static/pdfs/yourfile.pdf"
}
```

### Get Generated PDF

```http
GET /static/pdfs/{filename}.pdf
```

Downloads the generated PDF.

## Usage

### Local Development

1. **Build and run with Docker:**

   ```sh
   make build
   make run
   ```

   Or use Docker Compose:

   ```sh
   make up
   ```

2. **Access the API:**

   - Health: [http://localhost:8080/healthz](http://localhost:8080/healthz)
   - PDF: [http://localhost:8080/v1/pdf](http://localhost:8080/v1/pdf)
   - Static files: [http://localhost:8080/static/pdfs/](http://localhost:8080/static/pdfs/)

### REST Client Examples

See uno.rest for example requests.

## Project Structure

- main.go: Main server and API logic
- pdf.go: PDF rendering utilities
- pdfs: Output directory for generated PDFs
- Dockerfile: Docker build instructions
- uno.rest: REST client examples

## Dependencies

- [Go Fiber](https://gofiber.io/) for HTTP server
- [go-wkhtmltopdf](https://github.com/SebastiaanKlippert/go-wkhtmltopdf) for PDF generation
