package main

import (
	"boilerplate-go-rest/bootstrap"
)

// @title           Go API Boilerplate
// @version         1.0
// @description     Clean architecture Go API boilerplate with JWT, RBAC, and more.

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization

// @Security BearerAuth
func main() {
	bootstrap.Init()
}
