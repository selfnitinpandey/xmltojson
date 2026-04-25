# XML to JSON Converter (Dynamic) in Go

A lightweight utility in Go to convert XML data into a dynamic JSON-like map without predefined structs.

## 🚀 Why this project?

Most Go XML parsing examples require predefined structs, which makes handling dynamic or unknown XML structures difficult.

This project provides:

* ✅ Dynamic XML parsing (no structs required)
* ✅ Support for nested elements
* ✅ Attribute handling
* ✅ Automatic array conversion for repeated elements
* ✅ Text node support

Ideal for:

* Log parsing (e.g., syslog, firewall logs)
* Config processing
* Unknown or flexible XML schemas

---

## ⚙️ How it works

The function uses Go's `xml.Decoder` to stream tokens and builds a nested `map[string]interface{}` using stacks.

### Key Features:

* Maintains hierarchy using a stack
* Converts repeated XML tags into arrays
* Stores attributes as key-value pairs
* Handles text content using `_value` key when needed

---

## 📦 Function Signature

```go
func xmlToMap(decoder *xml.Decoder) (map[string]interface{}, error)
```

---

## 🧪 Example Usage

```go
package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
)

func main() {
	xmlData := `<user id="1"><name>John</name><role>admin</role></user>`

	decoder := xml.NewDecoder(strings.NewReader(xmlData))
	result, _ := xmlToMap(decoder)

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(jsonData))
}
```

---

## 📄 Example Output

```json
{
  "user": {
    "id": "1",
    "name": "John",
    "role": "admin"
  }
}
```

---

## 🧠 How Data is Mapped

| XML Feature       | JSON Representation |
| ----------------- | ------------------- |
| Element           | Key                 |
| Attribute         | Key-value pair      |
| Nested Elements   | Nested objects      |
| Repeated Elements | Array               |
| Text Content      | `_value` field      |

---

## ⚠️ Limitations

* Does not validate XML schema
* Mixed content (text + children) stored under `_value`
* Large XML files may need optimization

---

## 💡 Use Cases

* Firewall/syslog XML parsing
* Dynamic API responses
* ETL pipelines
* Config transformation tools

---

## 🛠️ Future Improvements

* Streaming large XML support
* Custom key mapping
* XML namespace handling
* Performance optimizations

---

## 📌 Author

Nitin Pandey
Backend Developer (Golang & Python)

---
