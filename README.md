# Microservices E-Commerce Project

Welcome to the Microservices E-Commerce Project! This document explains the architecture, modules, dependencies, and overall data flow so you can easily understand and navigate the codebase.

## 🎯 Architectural Pattern: Hexagonal Architecture (Ports and Adapters)

This project strictly follows **Hexagonal Architecture**. The primary goal of this architecture is to isolate the **Core Business Logic** from external concerns (like databases, APIs, or frameworks). 

Instead of your core code talking directly to a database, you use **Ports** (interfaces) and **Adapters** (concrete implementations of those interfaces).

- **Core/Domain**: Pure Go code containing business rules (e.g., `order.go`). It knows nothing about databases or HTTP/gRPC.
- **Ports**: Interfaces defining what the Core needs (e.g., "I need a way to `Save()` an order", "I need a way to `Charge()` a payment").
- **Adapters**: The external implementations (e.g., a MySQL Adapter that knows how to write to the database, or a gRPC Adapter that knows how to talk to another service).

---

## 📦 Project Modules

The project is split into four distinct, independent Go modules:

### 1. `microservices-proto` (The Contract Layer)
- **Role**: Contains all the Protocol Buffer (`.proto`) files and the auto-generated Go code.
- **Functionality**: Defines the exact data structures (`Message`) and functions (`Service`) that the microservices use to communicate with each other over gRPC. Because all microservices import this module, they are guaranteed to share the exact same communication contract.

### 2. `order` (The Order Microservice)
- **Role**: Handles customer facing functionality for placing e-commerce orders.
- **Functionality**: Exposes a gRPC server on port `3000`. When an order is placed, it calculates the items, writes the order to the MySQL `order` database schema, and then acts as a *gRPC Client* to securely trigger the payment in the Payment microservice.

### 3. `payment` (The Payment Microservice)
- **Role**: Securely handles charging customers.
- **Functionality**: Runs a gRPC server on port `3001` waiting for requests from the `order` service. When a request arrives, it validates the payment, processes the charge, and saves the transaction record to the MySQL `payment` database schema.

### 4. `e2e` (End-to-End Testing Layer)
- **Role**: Ensures everything works together flawlessly in a production-like environment.
- **Functionality**: Uses `docker-compose` to spin up a MySQL container, the Order service, and the Payment service. The tests then fire real gRPC requests through the network to verify the services accurately communicate and persist their data.

---

## ⚙️ Core Dependencies and Technologies

- **[gRPC](https://grpc.io/)**: The high-performance remote procedure call framework used for inter-service communication (Order -> Payment). It is much faster and more structured than traditional REST HTTP APIs.
- **[MySQL](https://www.mysql.com/)**: The relational database used to store state. For microservice independence, the database is logically split into two completely separate schemas (`order` and `payment`).
- **[GORM](https://gorm.io/)**: The Object-Relational Mapping (ORM) library used within the database adapters to easily insert and query records using Go structs instead of raw SQL strings.
- **[Testcontainers-Go](https://golang.testcontainers.org/)**: Used in your Integration Tests to programmatically spin up disposable Docker containers (like a fresh MySQL database) so your tests run in a completely clean, isolated environment every time.
- **[Docker & Docker Compose](https://www.docker.com/)**: Used to containerize the microservices. `docker-compose` is specifically used in the `e2e` suite to boot the entire cluster instantly with one command.
- **[Kubernetes & Skaffold](https://kubernetes.io/)**: Production-ready deployment setup. The `kubernetes` manifests map out how the services deploy, scale, and route traffic within a cluster, while `skaffold.yaml` automates the local build-and-deploy workflow.

---

## 🔄 The Data Flow (How It All Connects)

When a `CreateOrder` request is sent to the Order Microservice:

1. **gRPC Adapter (Order)**: The `server.go` receives the gRPC request payload over the network.
2. **Core API (Order)**: The adapter converts the payload into a pure `domain.Order` struct and passes it to the Core Business Logic (`api.go`).
3. **Database Port (Order)**: The Core tells the Database Adapter (via the interface) to save the order to the `order` database.
4. **Payment Port (Order)**: The Core tells the Payment Adapter to charge the customer.
5. **gRPC Client (Order -> Payment)**: The Order's Payment Adapter makes a network call to the Payment Microservice.
6. **gRPC Adapter (Payment)**: The Payment Microservice receives the request on port `3001`.
7. **Database Port (Payment)**: The Payment Microservice successfully processes the logic and saves the record to the `payment` database schema.
8. **Completion**: The Payment Service responds `Success` to the Order Service, which finally responds back to the original caller with the newly generated `OrderId`.

This strict unidirectional data flow ensures that your Application Core never knows *how* anything is saved or networking is handled—making your services incredibly easy to test, maintain, and upgrade!
