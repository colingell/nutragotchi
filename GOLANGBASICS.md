GoLang basics and where found in this repository


1) Hello
This one is pretty straight forward so I'll include it here
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
}

2) Variables
These are use at various places in this project such as line 41 in data.go
var products = []product{
In that example it's also made into a slice
another example on line 183 of handlers
var hint, explanation string
In the above there are 2 variables which are created and defined to the type string

3) User input
See `kiosk/examples/name/main.go` for a separate terminal example. Run it with:
cd kiosk
go run ./examples/name


4) if-else
used on line 508 of app.js to give different feedback reponses depending on the answers given

5) loops
used several times in main_test.go
example
for i := 0; i < requestCount; i++ {
		go func() {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/pet", nil))
			statuses <- recorder.Code
		}()
	}
it's intialised with i :=0
defines it as a integer variable with the value 0
uses i++ to increment the value of i as long as this is less than the value of requestCount

6) functions
These are used multiple times throughout the project.  In goLang these are written as func, which is short for function

7) slices
use these instead of arrays, arrays in goLang are of a fixed length this is good for keeping the code tigther and less defined.  but for use cases defining it as []int{} means you can add to it like it would be an array in javascript
you can then use it to do things like appending items
items := []string{"skin", "dental"}
items = append(items, "liver", "renal")

8) maps
We used these in pet.go.  these are used because the products don't just target one condition.  instead they target various conditions using map which does the serealisation and deserealisation


9) structs
use in data.go to define all the types 

10) error-handling
used in our handlers.go and main_test.go files


11) goroutine
We added one in main_test.go to exercise concurrent handler requests
it's achieved by placing go infront of a func so that it doesn't wait on anything else finishing


12) switch
added a switch statement in pet.go.  the same functionality could also be achieved using else-if.  But this uses switch to demonstrate usage.