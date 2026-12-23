`yaml` is a Go package that reads and writes YAML the way [JSON v2](https://pkg.go.dev/encoding/json/v2) reads and writes JSON.

It is for Go programs whose data comes as JSON and as YAML, such as API descriptions and configuration files. The types
you have for JSON work for YAML as they are: the same `json` struct tags, the same methods for marshalling and
unmarshalling, and the same options. There is no second set of tags to keep in step.
