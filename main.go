package main

import (
    "fmt"
    "log"
    "net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html")

    fmt.Fprint(w, `
    <!DOCTYPE html>
    <html>
    <head>
        <title>Golang DevOps Dashboard</title>
        <style>
            body {
                background: #0f172a;
                color: white;
                font-family: Arial;
                text-align: center;
                padding: 80px;
            }
            .card {
                background: #1e293b;
                padding: 30px;
                border-radius: 15px;
                max-width: 600px;
                margin: auto;
            }
            h1 { color: #00ADD8; }
            h3 { color: #22c55e; }
        </style>
    </head>
    <body>
        <div class="card">
            <h1>Golang DevOps Dashboard</h1>
            <h2>Welcome to Go Application</h2>
            <p>Language: Golang</p>
            <p>Deployment: Docker</p>
            <p>Application Port: 8080</p>
            <h3>Application Running Successfully</h3>
        </div>
    </body>
    </html>
    `)
}

func health(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprint(w, `{"status":"Healthy"}`)
}

func main() {
    http.HandleFunc("/", home)
    http.HandleFunc("/health", health)

    log.Println("Server running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
