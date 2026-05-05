package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "WEX Challenge API",
    "description": "API to store and retrieve purchase transactions with currency conversion.",
    "version": "1.0"
  },
  "host": "{{.Host}}",
  "basePath": "{{.BasePath}}",
  "schemes": {{ marshal .Schemes }},
  "security": [{"basicAuth": []}],
  "securityDefinitions": {
    "basicAuth": {
      "type": "basic"
    }
  },
  "paths": {
    
    "/api/v1/purchases": {
    
      "post": {
        "summary": "Store a purchase transaction",
        "description": "Stores a purchase in USD with generated unique identifier.",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "tags": ["Purchases"],
        "security": [{"basicAuth": []}],
        "parameters": [
          {
            "in": "body",
            "name": "body",
            "required": true,
            "schema": {
              "type": "object",
              "required": ["description", "transaction_date", "purchase_amount"],
              "properties": {
                "description": {"type": "string", "maxLength": 50},
                "transaction_date": {"type": "string", "example": "2025-04-20"},
                "purchase_amount": {"type": "number", "example": 42.57}
              }
            }
          }
        ],
        "responses": {
          "201": {
            "description": "Purchase created",
            "schema": {
              "type": "object",
              "properties": {
                "id": {"type": "string"},
                "description": {"type": "string"},
                "transaction_date": {"type": "string"},
                "purchase_amount": {"type": "number"}
              }
            }
          },
          "400": {
            "description": "Bad request",
            "schema": {
              "type": "object",
              "properties": {"error": {"type": "string"}}
            }
          }
        }
      },
      "get": {
        "summary": "List stored purchases",
        "description": "Returns all stored purchase transactions when id is not specified. When target_currency is provided, values are converted for each transaction.",
        "produces": ["application/json"],
        "tags": ["Purchases"],
        "security": [{"basicAuth": []}],
        "parameters": [
          {"name": "target_currency", "in": "query", "required": false, "type": "string"}
        ],
        "responses": {
          "200": {
            "description": "List of purchases (USD when target_currency is omitted, converted values otherwise)",
            "schema": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "id": {"type": "string"},
                  "description": {"type": "string"},
                  "transaction_date": {"type": "string"},
                  "purchase_amount": {"type": "number"},
                  "original_usd_amount": {"type": "number"},
                  "exchange_rate": {"type": "number"},
                  "target_currency": {"type": "string"},
                  "converted_amount": {"type": "number"}
                }
              }
            }
          },
          "422": {"description": "Conversion unavailable"},
          "502": {"description": "Currency provider unavailable"},
          "500": {"description": "Internal server error"}
        }
      }      
    },
    "/api/v1/purchases/{id}": {
      "get": {
        "summary": "Retrieve purchase in target currency",
        "description": "Retrieves a purchase converted to target currency using Treasury rate <= purchase date in the last 6 months.",
        "produces": ["application/json"],
        "tags": ["Purchases"],
        "security": [{"basicAuth": []}],
        "parameters": [
          {"name": "id", "in": "path", "required": true, "type": "string"},
          {"name": "target_currency", "in": "query", "required": true, "type": "string"}
        ],
        "responses": {
          "200": {
            "description": "Converted purchase",
            "schema": {
              "type": "object",
              "properties": {
                "id": {"type": "string"},
                "description": {"type": "string"},
                "transaction_date": {"type": "string"},
                "original_usd_amount": {"type": "number"},
                "exchange_rate": {"type": "number"},
                "target_currency": {"type": "string"},
                "converted_amount": {"type": "number"}
              }
            }
          },
          "400": {"description": "Bad request"},
          "404": {"description": "Not found"},
          "422": {"description": "Conversion unavailable"},
          "502": {"description": "Currency provider unavailable"}
        }
      }
    }
  }
}`

var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "localhost:8080",
	BasePath:         "/",
	Schemes:          []string{"http"},
	Title:            "WEX Challenge API",
	Description:      "API to store and retrieve purchase transactions with currency conversion.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
