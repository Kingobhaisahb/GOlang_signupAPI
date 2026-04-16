# Golang Signup API

A backend API built using Golang and MySQL that allows users to register by sending JSON data.

## Features

* REST API using Go (net/http)
* JSON request handling
* MySQL database integration
* User signup functionality

## Tech Stack

* Golang
* MySQL
* REST API

## API Endpoint

POST /signup

Request Body:
{
"email": "[user@gmail.com](mailto:user@gmail.com)",
"password": "1234"
}

Response:
User saved successfully

## How to Run

1. Install Go
2. Run `go mod init`
3. Install MySQL driver:
   go get github.com/go-sql-driver/mysql
4. Run:
   go run main.go
