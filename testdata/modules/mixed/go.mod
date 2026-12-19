// 版本重复 🔎 v1.2.3
module example.com/mixed

go 1.25.0
toolchain go1.26.0

require example.com/a v1.2.3 // example.com/a v1.2.3
require (
	"example.com/\x62"  "v1.2.3" // indirect
	example.com/legacy v2.0.0+incompatible
	example.com/sdk/v2 v2.1.0-rc.1
	example.com/snapshot v0.0.0-20240203123456-0123456789ab
	example.com/short v1.2
	example.com/build v1.2.0+build.7
)

replace (
	example.com/a => "../本地 库"
	example.com/b v1.2.3 => example.com/fork v1.2.4
)

exclude (
	example.com/a v1.2.4
	example.com/sdk/v2 v2.1.0
)
