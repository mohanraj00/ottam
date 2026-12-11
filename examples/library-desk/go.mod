module github.com/mohanraj00/ottam/examples/library-desk

go 1.27

require github.com/mohanraj00/ottam/host v0.1.0

require (
	github.com/mohanraj00/ottam/core v0.1.0 // indirect
	github.com/mohanraj00/vazhi/core v0.1.0 // indirect
)

// The example uses the core and the host of this checkout.
replace (
	github.com/mohanraj00/ottam/core => ../../core
	github.com/mohanraj00/ottam/host => ../../host
)
