//  Convert xml to Map

package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
)

func xmlToMap(decoder *xml.Decoder) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	stack := []map[string]interface{}{result}
	keyStack := []string{}
	textStack := []string{}

	for {
		tok, err := decoder.Token()
		if err != nil {
			break
		}

		switch t := tok.(type) {
		case xml.StartElement:
			elem := make(map[string]interface{})
			for _, attr := range t.Attr {
				elem[attr.Name.Local] = attr.Value
			}

			parent := stack[len(stack)-1]
			key := t.Name.Local

			if existing, found := parent[key]; found {
				switch v := existing.(type) {
				case []interface{}:
					parent[key] = append(v, elem)
				default:
					parent[key] = []interface{}{v, elem}
				}
			} else {
				parent[key] = elem
			}

			stack = append(stack, elem)
			keyStack = append(keyStack, key)
			textStack = append(textStack, "")

		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if len(text) > 0 {
				textStack[len(textStack)-1] += text
			}

		case xml.EndElement:
			key := keyStack[len(keyStack)-1]
			parent := stack[len(stack)-2]
			current := stack[len(stack)-1]
			text := strings.TrimSpace(textStack[len(textStack)-1])

			if len(current) == 0 && text != "" {
				switch val := parent[key].(type) {
				case []interface{}:
					parent[key].([]interface{})[len(val)-1] = text
				default:
					parent[key] = text
				}
			} else if text != "" {
				current["_value"] = text
			}

			stack = stack[:len(stack)-1]
			keyStack = keyStack[:len(keyStack)-1]
			textStack = textStack[:len(textStack)-1]
		}
	}

	return result, nil
}
func main() {
	xmlData := `<user id="1"><name>John</name><role>admin</role></user>`
	decoder := xml.NewDecoder(strings.NewReader(xmlData))
	result, _ := xmlToMap(decoder)
	jsonData, _ := json.MarshalIndent(result, "", " ")
	fmt.Println(string(jsonData))
}
