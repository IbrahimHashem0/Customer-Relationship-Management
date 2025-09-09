# Customer Relationship Management (CRM) System

## Overview
The Customer Relationship Management (CRM) System is a Go-based application designed to manage customer leads efficiently.  
It provides RESTful API endpoints for creating, reading, updating, and deleting leads, backed by an SQLite database.  
The project is modular with separate packages for database connection and lead operations, making it maintainable and extensible.

## Features
- **Lead Management**: Create, view, update, and delete customer leads with details such as Name, Company, Email, and Phone.  
- **Database Integration**: Stores lead information in an SQLite database using GORM ORM.  
- **RESTful API Endpoints**:
  - `GET /api/v1/lead` – Retrieve all leads
  - `GET /api/v1/lead/:id` – Retrieve a single lead by ID
  - `POST /api/v1/lead` – Create a new lead
  - `PUT /api/v1/lead/:id` – Update an existing lead
  - `DELETE /api/v1/lead/:id` – Delete a lead
- **Input Validation**: Ensures required fields are provided and email format is correct.  
- **Logging**: Logs incoming requests for monitoring and debugging.  
- **Seed Data**: Pre-populated leads for testing and demonstration.

## Technologies & Concepts Used
- **Programming Language**: Go (Golang)  
- **Frameworks & Libraries**:
  - Fiber – Web framework for handling HTTP requests efficiently  
  - GORM – ORM for database operations with SQLite  
  - Validator – Struct input validation  
- **Architecture**: Modular with separate packages for `database` and `lead`  
- **OOP Approach**: Leads are represented as structs with encapsulated fields

## Installation
1. Clone the repository:  
`git clone https://github.com/IbrahimHashem0/Customer-Relationship-Management.git`
2. Navigate to the project folder:  
`cd Customer-Relationship-Management`
3. Initialize Go modules:  
`go mod tidy`
4. Run the application:  
`go run main.go`
5. The server will start at:  
`http://localhost:3000`

## Usage
Use any API client (Postman, curl, etc.) to interact with the endpoints:
- Create a lead: `POST /api/v1/lead`
- Retrieve all leads: `GET /api/v1/lead`
- Retrieve a single lead: `GET /api/v1/lead/:id`
- Update a lead: `PUT /api/v1/lead/:id`
- Delete a lead: `DELETE /api/v1/lead/:id`

**Notes:**
- All input is validated for required fields and proper email format.  
- Logging middleware prints HTTP method and path for each request.  
- Seed data is automatically added if the database is empty.

## Future Improvements
- Add authentication and user roles for secured access.  
- Implement search and filtering for leads (e.g., by Company or Name).  
- Expand database support to PostgreSQL or MySQL for production use.  
- Add unit tests for API endpoints to ensure reliability.

## License
This project is open-source under the MIT License.
