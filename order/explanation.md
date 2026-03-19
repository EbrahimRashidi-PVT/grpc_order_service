# Order Microservice Architecture Explanation

This document explains the architecture, modules, and flow of the Order microservice. This project follows the **Hexagonal Architecture** (also known as Ports and Adapters) pattern in Golang.

## 1. What is Hexagonal Architecture?

The core idea of Hexagonal Architecture is to separate the application's central business logic from external dependencies (like databases, UIs, or external APIs). 

We achieve this by using **Ports** and **Adapters**:
- **Core (Domain & API)**: Contains the pure business rules. It knows *nothing* about databases, HTTP, or gRPC.
- **Ports**: Interfaces that define how the core communicates with the outside world.
- **Adapters**: The actual implementations of the Ports (e.g., a MySQL database adapter, or a gRPC server adapter).

```mermaid
graph LR
    Client((Client)) -->|gRPC Request| gRPC_Adapter
    
    subgraph Driving Adapters
        gRPC_Adapter[gRPC Adapter\nadapters/grpc/grpc.go]
    end

    subgraph Hexagonal Core
        APIPort(ports.APIPort)
        CoreApi[Core API Logic\napplication/core/api/api.go]
        Domain[Domain Models\napplication/core/domain/order.go]
        DBPort(ports.DBPort)
        
        gRPC_Adapter -->|PlaceOrder| APIPort
        APIPort --> CoreApi
        CoreApi -.->|Uses| Domain
        CoreApi -->|Save| DBPort
    end

    subgraph Driven Adapters
        DB_Adapter[Database Adapter\nadapters/db/db.go]
    end
    
    DBPort --> DB_Adapter
    DB_Adapter -->|SQL Queries| MySQL[(MySQL Database)]

    style Client fill:#f9f,stroke:#333,stroke-width:2px
    style Hexagonal Core fill:#eef,stroke:#33f,stroke-width:2px,stroke-dasharray: 5 5
    style CoreApi fill:#bbf,stroke:#33f,stroke-width:2px
    style Domain fill:#bbf,stroke:#33f,stroke-width:2px
    style APIPort fill:#ddf,stroke:#33f,stroke-width:2px,shape:hexagon
    style DBPort fill:#ddf,stroke:#33f,stroke-width:2px,shape:hexagon
    style Driving Adapters fill:#fee,stroke:#f33,stroke-width:2px
    style Driven Adapters fill:#fee,stroke:#f33,stroke-width:2px
    style gRPC_Adapter fill:#fbb,stroke:#f33,stroke-width:2px
    style DB_Adapter fill:#fbb,stroke:#f33,stroke-width:2px
    style MySQL fill:#ddd,stroke:#333,stroke-width:2px
```

---

## 2. Directory Structure & Modules

Here is how the directories are organized based on this architecture:

### `cmd/main.go`
- **Purpose**: The entry point of the application.
- **Logic**: This is where everything gets wired together (Dependency Injection).
  1. It reads configurations (like database URL and ports).
  2. It initializes the **Driven Adapter** (Database).
  3. It initializes the **Core Application** and injects the Database adapter into it.
  4. It initializes the **Driving Adapter** (gRPC server) and injects the Core Application into it.
  5. It starts the gRPC server.

### `config/config.go`
- **Purpose**: Centralized configuration management.
- **Logic**: Reads necessary variables from the environment (e.g., `PORT`, `DATA_SOURCE_URL`) and fails fast if they are missing or invalid, ensuring the app doesn't start in an inconsistent state.

### `internal/application/core/` (The Core Logic)
This is the heart of the application, completely isolated from external technologies.

#### `domain/order.go`
- **Purpose**: Defines the fundamental business models.
- **Logic**: Contains structs like `Order` and `OrderItem`. These are pure Go structs with no database tags (like `gorm`) or protobuf dependencies. It also contains business functions like `NewOrder()` to encapsulate creation logic.

#### `api/api.go`
- **Purpose**: Contains the application's use cases (business logic).
- **Logic**: The `Application` struct implements the use cases (e.g., `PlaceOrder`). It holds a reference to a `ports.DBPort` interface. When `PlaceOrder` is called, it performs any necessary business validation and then uses the injected database interface to save the order.

### `internal/ports/` (The Interfaces)
- **Purpose**: Defines the contracts between the Core and the Adapters.
- **Logic**:
  - `DBPort`: Defines what the Core expects the database adapter to be able to do (e.g., `Save(order)`, `Get(id)`).
  - `APIPort`: Defines what the external world (gRPC adapter) can ask the Core to do (e.g., `PlaceOrder()`).

### `internal/adapters/` (The Implementations)
These packages contain technology-specific code.

#### `db/db.go` (Driven Adapter)
- **Purpose**: Communicates with the MySQL database.
- **Logic**: 
  - Uses `gorm` as the ORM.
  - Defines database-specific models (`Order` and `OrderItem` struct with `gorm` tags) which map to database tables.
  - Implements the `ports.DBPort` interface.
  - Converts the pure domain models (`domain.Order`) into database models to save them, and vice versa when retrieving them.

#### `grpc/grpc.go` (Driving Adapter)
- **Purpose**: Handles incoming gRPC requests from clients.
- **Logic**:
  - Implements the gRPC server interface generated from the protobuf file.
  - Listens on a specific TCP port.
  - When a `Create` request comes in, it extracts the protobuf data, converts it into the pure `domain.Order` model, and passes it to the Core application via the `ports.APIPort`.
  - It then wraps the Core's response back into a protobuf response and sends it to the client.

### `proto/order/order.proto`
- **Purpose**: Defines the API contract.
- **Logic**: Language-agnostic definitions of the gRPC service and the messages (requests/responses) exchanged with clients.

---

## 3. Data Flow Example: Placing an Order

When a client sends a gRPC request to create an order (like the `grpcurl` test we ran), here is the exact step-by-step flow:

1. **Client (grpcurl)** sends a payload to `localhost:3000`.
2. **`adapters/grpc/grpc.go`** receives the `CreateOrderRequest` via gRPC.
3. The **gRPC Adapter** translates the Protobuf request into a pure `domain.Order` struct using `domain.NewOrder()`.
4. The **gRPC Adapter** calls `api.PlaceOrder(newOrder)` on the injected `ports.APIPort`.
5. **`application/core/api/api.go`** receives the request. It executes the core business logic (if any) and then calls `db.Save(order)` on the injected `ports.DBPort`.
6. **`adapters/db/db.go`** receives the `domain.Order`. It translates the domain object into its internal `gorm` `Order` model representing the database schema.
7. The **DB Adapter** executes the SQL `INSERT` commands via Gorm into MySQL.
8. Gorm sets the auto-generated database `ID` back onto the struct.
9. **`application/core/api/api.go`** returns the saved order (now containing the ID) back up to the gRPC adapter.
10. **`adapters/grpc/grpc.go`** receives the final result, formats it into a Protobuf `CreateOrderResponse`, and sends it back to the client over the network.
