module github.com/dhannyell/webgpu

go 1.25

require (
	github.com/dhannyell/webgpu/libs-android v0.0.0-20261223045547-348c0bc2c602
	github.com/dhannyell/webgpu/libs-darwin v0.0.0-20261223045547-8f6e41c5687b
	github.com/dhannyell/webgpu/libs-ios v0.0.0-20261223045547-6bc1645bb1be
	github.com/dhannyell/webgpu/libs-linux v0.0.0-20261223045548-58e2b74611ce
	github.com/dhannyell/webgpu/libs-windows v0.0.0-20261223045548-6c9e3caca7d7
	github.com/go-gl/glfw/v3.4/glfw v0.1.0-pre.1.0.20260628091122-0bd588dc30cf
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

retract v1.27.0 // published before deciding on a version scheme. we start at v1.0.0

retract v1.34.1 // served by the proxy under the old module path before the fork had its own tags
