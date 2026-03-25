module github.com/example/app

go 1.22

require (
	github.com/example/lib-a v0.0.0
	github.com/example/lib-b v0.0.0
)

require golang.org/x/text v0.16.0 // indirect

replace (
	github.com/example/lib-a => ../lib-a
	github.com/example/lib-b => ../lib-b
)
