# Roadmap

- **`MarshalWrite`:** writes to an `io.Writer`, as `UnmarshalRead` reads from an `io.Reader`.
- **Choose the indentation:** follow `jsontext.WithIndent`, where the YAML is now always
  indented by four spaces.
- **Several documents in one input:** all but the first are dropped without a word. An error,
  or a way to read them all, would show that something is missing.
