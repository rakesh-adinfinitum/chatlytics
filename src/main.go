package main

import (
	"fmt"
	"myapp/application"
	extractionrules "myapp/extractionRules"
)

func main() {
	fmt.Println("This is main function")
	application.CreateContext()
	extractionrules.UserMetricsExtraction()
}
