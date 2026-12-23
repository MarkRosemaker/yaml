## JSON v2 Options

This package supports the same options available in JSON v2 for encoding and decoding. You can use json struct tags to customize the YAML output just as you would with JSON.

```go
err := yaml.Unmarshal(data, &cfg, json.RejectUnknownMembers(true)) // reports a misspelled key
```

Options for the layout of JSON, such as `jsontext.WithIndent`, have no effect: the YAML is always indented by four spaces.

## What It Leaves Out

- Comments are not kept when YAML is read and written again.
- Of several documents in one input, separated by `---`, only the first is read.
