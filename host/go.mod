module github.com/mohanraj00/ottam/host

go 1.27

require (
	github.com/mohanraj00/ottam/core v0.1.0
	github.com/mohanraj00/vazhi/core v0.1.0
)

// In this repository, the host uses the core of the checkout. Go ignores this line when a different
// module needs the host. That module gets the core of the version above.
replace github.com/mohanraj00/ottam/core => ../core
