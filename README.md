# Node-RED with Docker

This repository provides a simple and automated setup to run **Node-RED** inside Docker using `docker-compose`. It includes password hashing support, environment setup, and an opinionated configuration for quick start.

---

## 📌 Overview

[Node-RED](https://nodered.org/) is a low-code programming tool for wiring together hardware devices, APIs, and online services. This setup helps you:

* Run Node-RED in a containerized environment.
* Secure login with hashed passwords (bcrypt).
* Quickly start, stop, and manage with `make` commands.

---

## 🚀 Features

* **Docker Compose** setup for easy deployment.
* **Password hashing tool** (Go-based) to generate secure bcrypt hashes.
* **Custom Node-RED settings** with projects enabled.
* **Makefile automation** for common tasks.

---

## 📂 Repository Structure

```
.
├── bcrypt.go             # Go utility to generate bcrypt password hash
├── docker-compose.yml    # Docker Compose configuration
├── Makefile              # Automation (generate password, run container, etc.)
├── node-red-settings.js  # Node-RED custom settings
└── README.md             # Project documentation
```

---

## ✅ Requirements

Before you begin, make sure you have installed:

* [Docker](https://docs.docker.com/get-docker/)
* [Docker Compose](https://docs.docker.com/compose/install/)
* [Go](https://go.dev/dl/) (optional, only if you want to run `bcrypt.go` locally)

---

## 🔧 Setup & Usage

1. **Clone this repository**

```bash
git clone https://github.com/andriantp/nodered.git nodeRed
cd nodeRed
```

2. **Generate bcrypt password**

   * Option 1: Use built-in Makefile command

     ```bash
     make pass
     ```
   * Option 2: Use [online bcrypt generator](https://bcrypt-generator.com/) and copy the hash.

3. **Update Node-RED settings**

   * Open `node-red-settings.js`
   * Find the `adminAuth` section and paste your bcrypt hash under `password`.

4. **Start Node-RED container**

```bash
make up
```

5. **Access Node-RED**

   * Open: [http://localhost:1880](http://localhost:1880)
   * Login with the username and password you configured.

---

## ⚠️ Troubleshooting

* **Port already in use (1880)** → Stop the conflicting service or change the port in `docker-compose.yml`.
* **Password not working** → Ensure you copied the full bcrypt hash correctly.
* **Container not starting** → Check logs with:

  ```bash
  docker-compose logs -f
  ```

---

## 📖 Extended Documentation

For a detailed step-by-step guide, read the article:
👉 [Node-RED: How to Install Node-RED with Docker](https://andriantriputra.medium.com/node-red-how-to-install-node-red-with-docker-9ff5f794454a)

---

## 🤝 Contributing

Contributions are welcome! Please fork this repo and submit a pull request. Issues and feature requests can be reported via GitHub Issues.

---

## 📜 License

This project is licensed under the MIT License — feel free to use and modify.
