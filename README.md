# Go URL Shortener API

A lightweight, high-performance REST API built entirely with Go's standard library. It converts long URLs into 6-character short codes, handles automated redirection, and tracks usage statistics in real-time.

## Architecture & Design
* **Zero Dependencies:** Built exclusively using standard libraries (`net/http`, `sync`).
* **Concurrency-Safe:** Utilizes `sync.RWMutex` to ensure thread-safe read/write operations against the in-memory data store.
* **CORS Enabled:** Includes built-in middleware to handle Cross-Origin Resource Sharing.
* **RESTful Routing:** Custom multiplexer cleanly handles route prefixing and method validation.

## API Endpoints

| Method | Endpoint | Description | Request Body |
| :--- | :--- | :--- | :--- |
| `GET` | `/` | API status and information | - |
| `POST` | `/shorten` | Generate a new short URL | `{"url": "https://..."}` |
| `GET` | `/{code}` | HTTP 301 Redirect to the original URL | - |
| `GET` | `/stats/{code}` | Retrieve click statistics for a specific URL | - |
| `GET` | `/all` | List all active short URLs in the store | - |

## Example Usage

**Request:** `POST /shorten`
```json
{
  "url": "[https://github.com/Avnish-git/url-shortener-go](https://github.com/Avnish-git/url-shortener-go)"
}