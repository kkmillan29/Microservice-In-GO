# Sensor Data Processing Microservice Architecture

This project implements a microservice architecture for processing sensor data, with the following components:

- **Microservice A**: Generates sensor data streams with configurable frequency
- **Microservice B**: Receives, processes, and stores sensor data, providing REST API endpoints for data access

## Architecture

The system follows Clean Architecture principles and uses:
- Go programming language
- Echo framework for REST APIs
- gRPC for inter-service communication
- MySQL for data storage
- Docker for containerization

![Architecture Diagram](./docs/architecture_diagram.png)

## Database Schema

The database schema is designed to efficiently store and query sensor data:

![Entity Relationship Diagram](./docs/erd.png)

## Features

### Microservice A
- Generates sensor data with configurable frequency
- Supports multiple sensor types
- Sends data to Microservice B via gRPC

### Microservice B
- Receives data from multiple Microservice A instances
- Stores data in MySQL database
- Provides REST API endpoints for:
  - Data retrieval by ID combination
  - Data retrieval by time range
  - Data retrieval by combined filters
  - Data deletion with filters
  - Data editing with filters
  - Pagination support
- Authentication and authorization for API access

## Setup and Deployment

### Prerequisites
- Docker and Docker Compose
- Go 1.20+
- MySQL 8.0+

### Running the Application
```bash
# Clone the repository
git clone <repository-url>

# Navigate to the project directory
cd sensor-microservices

# Start the services using Docker Compose
docker-compose up -d
```

## API Documentation

API documentation is available via Swagger UI at:
```
http://localhost:8080/swagger/index.html
```

A Postman collection is also provided in the `docs` directory for testing the API endpoints.

## Optional Features

- Load balancing and auto-scaling
- Jenkins pipeline for CI/CD
- Load testing results
- Security scan reports

## License

[MIT License](LICENSE)