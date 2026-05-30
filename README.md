# Initial Setup
- install go if not already installed
    - update the go version in all "go.mod" files on line 3
- run `go get` (equivalent to `npm install`)
- replace the hard coded java versions in "main.go" with your personal ones
    - be sure to use `\` as directory delimiter
    - don't include "\bin"

# Build and run
- Note that at the moment the code is written for windows
- `go build main.go` creates "main.exe" which can be executed in any way and in any location