# Competitive-Programming

## Local setup

### Auto input format detection

Paste input in `input.txt`, and then run program like so:

```Bash
go run -ldflags "-X main.RunEnv=local" main.go
```

For vscode you can use something like coderunner extention to execute file on shortcut, with settings like this:

```json
...
"code-runner.executorMap": {
  ...
  "go": "go run -ldflags \"-X main.RunEnv=local\" \"$file\"",
  ...
```

### Template VSCode collapse

You can use settings like this:

```json
"[go]": {
  ...
  "editor.foldingStrategy": "indentation"
  ...
```

To make vscode aware of `// region template` and collapse the whole thing.

## CodeForces setup

Select go compiler and submit `main.go`
