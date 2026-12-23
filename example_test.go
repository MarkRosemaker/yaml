package yaml_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/MarkRosemaker/yaml"
)

type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email,omitzero"`
}

func Example() {
	b, err := yaml.Marshal(Person{Name: "John Doe", Age: 30})
	if err != nil {
		panic(err)
	}

	fmt.Print(string(b))

	var p Person
	if err := yaml.Unmarshal(b, &p); err != nil {
		panic(err)
	}

	fmt.Println(p.Name, p.Age)
	// Output:
	// name: John Doe
	// age: 30
	// John Doe 30
}

// The options are those of encoding/json/v2.
func ExampleUnmarshal_options() {
	var p Person

	err := yaml.Unmarshal([]byte("name: Ada\nagee: 36\n"), &p, json.RejectUnknownMembers(true))
	fmt.Println(errors.Is(err, json.ErrUnknownName))
	// Output: true
}
