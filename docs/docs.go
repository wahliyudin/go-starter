package docs

import "github.com/swaggo/swag"

const docTemplate = `{
    "swagger": "2.0",
    "info": {
        "description": "Production-grade Go starter with Clean Architecture.",
        "title": "Go Roadmap API",
        "version": "1.0"
    },
    "basePath": "{{.BasePath}}",
    "paths": {}
}`

var SwaggerInfo = &swag.Spec{
    Version:          "1.0",
    Host:             "",
    BasePath:         "/api/v1",
    Schemes:          []string{"http", "https"},
    Title:            "Go Roadmap API",
    Description:      "Production-grade Go starter with Clean Architecture.",
    InfoInstanceName: "swagger",
    SwaggerTemplate:  docTemplate,
}

func init() {
    swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
