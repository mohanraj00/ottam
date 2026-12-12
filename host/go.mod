module github.com/mohanraj00/ottam/host

go 1.27

require (
	github.com/mohanraj00/ottam/core v0.0.0
	github.com/mohanraj00/vazhi/core v0.1.0
)

// The host uses the core of this checkout.
replace github.com/mohanraj00/ottam/core => ../core
