module dingdong-pipeline-range/test

go 1.26.10

require dingdong-pipeline-range/backend v0.0.0

require (
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/tjfoc/gmsm v1.4.1 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace dingdong-pipeline-range/backend => ../src/backend
