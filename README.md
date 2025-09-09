# Customer Relationship Management (CRM) System



# 📌 Overview

##### The Customer Relationship Management (CRM) System is a Go-based application designed to manage customer leads efficiently. It provides RESTful API endpoints for creating, reading, updating, and deleting leads, backed by an SQLite database. The project is structured with separate packages for database connection and lead operations, making it modular and maintainable.

# 

# ✨ Features

##### 

##### Lead Management – Create, view, update, and delete customer leads with details like Name, Company, Email, and Phone.

##### 

##### Database Integration – Stores lead information in an SQLite database using GORM ORM.

##### 

##### RESTful API Endpoints – Provides endpoints for:

##### 

##### GET /api/v1/lead – Retrieve all leads

##### 

##### GET /api/v1/lead/:id – Retrieve a single lead by ID

##### 

##### POST /api/v1/lead – Create a new lead

##### 

##### PUT /api/v1/lead/:id – Update an existing lead

##### 

##### DELETE /api/v1/lead/:id – Delete a lead

##### 

##### Input Validation – Ensures required fields are provided and email format is correct.

##### 

##### Logging – Logs incoming requests for monitoring and debugging.

##### 

##### Seed Data – Pre-populated leads for testing and demonstration.

##### 

# ⚙️ Technical Highlights

# 

##### Programming Language – Go (Golang)

##### 

##### Frameworks \& Libraries:

##### 

##### Fiber – Web framework for handling HTTP requests efficiently

##### 

##### GORM – ORM for database operations with SQLite

##### 

##### Validator – For struct input validation

##### 

##### Architecture: Modular structure with separate packages for database (database) and lead management (lead).

##### 

##### Object-Oriented Approach – Leads are represented as structs with encapsulated fields, enabling maintainability and extensibility.

##### 

# 🔮 Future Improvements

##### 

##### Add authentication and user roles for secured access.

##### 

##### Implement search and filtering for leads (e.g., by Company or Name).

##### 

##### Expand database support to PostgreSQL or MySQL for production use.

##### 

##### Add unit tests for API endpoints to ensure reliability.

