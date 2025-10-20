## 🚀 Golang Event Transformation Task

This project implements an HTTP server in Go that receives event data, processes it asynchronously via channels and goroutines, reformats it into a structured JSON format, and sends it to a [webhook.site](https://webhook.site/) endpoint.

---

### 🧠 What It Does

1. Accepts incoming POST requests at `/event` with a raw JSON payload.
2. Sends each request to a **Golang channel**.
3. A **worker goroutine** reads from the channel, formats the data into a proper JSON structure.
4. Posts the formatted JSON to your **webhook.site** URL.

---

### 🏗️ Features
- Concurrency using **goroutines** and **channels**.
- Clean JSON transformation (raw ➡️ structured).
- Non-blocking processing for multiple requests.
- Well-commented and beginner-friendly.

---

### ⚙️ How to Run

1. **Clone the Repository:**
   ```bash
   git clone https://github.com/yourusername/golang-task-vignesh.git
   cd golang-task-vignesh
   ```

2. **Set up Webhook URL:**
   - Go to [https://webhook.site](https://webhook.site)
   - Copy your unique URL.
   - Set it as an environment variable:
     ```bash
     export WEBHOOK_URL=https://webhook.site/your-unique-url
     ```

3. **Run the Server:**
   ```bash
   go run main.go
   ```

4. **Send a Test Request:**
   ```bash
   curl -X POST http://localhost:8080/event \
   -H "Content-Type: application/json" \
   -d @sample_input.json
   ```

5. **Check Output:**
   - You’ll see a success message in your terminal.
   - Visit your webhook.site page to view the formatted event JSON.

---

### 📘 Example
**Input (sample_input.json):**
```json
{
  "ev": "contact_form_submitted",
  "et": "form_submit",
  "id": "cl_app_id_001",
  "uid": "cl_app_id_001-uid-001",
  "mid": "cl_app_id_001-uid-001",
  "t": "Vegefoods - Free Bootstrap 4 Template by Colorlib",
  "p": "http://shielded-eyrie-45679.herokuapp.com/contact-us",
  "l": "en-US",
  "sc": "1920 x 1080",
  "atrk1": "form_varient",
  "atrv1": "red_top",
  "atrt1": "string",
  "uatrk1": "name",
  "uatrv1": "iron man",
  "uatrt1": "string"
}
```

**Output (sent to webhook.site):**
```json
{
  "event": "contact_form_submitted",
  "event_type": "form_submit",
  "app_id": "cl_app_id_001",
  "user_id": "cl_app_id_001-uid-001",
  "message_id": "cl_app_id_001-uid-001",
  "page_title": "Vegefoods - Free Bootstrap 4 Template by Colorlib",
  "page_url": "http://shielded-eyrie-45679.herokuapp.com/contact-us",
  "browser_language": "en-US",
  "screen_size": "1920 x 1080",
  "attributes": {
    "form_varient": {
      "value": "red_top",
      "type": "string"
    }
  },
  "traits": {
    "name": {
      "value": "iron man",
      "type": "string"
    }
  }
}
```

---

### 🧑‍💻 Author
**Vignesh** — Passionate developer skilled in Python, Golang, and web technologies. This project demonstrates event-driven design, concurrency, and API integration in Go.