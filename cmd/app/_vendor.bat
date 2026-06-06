go mod tidy
rem go clean -cache -modcache
go get -u ./../...
go mod vendor
rem make -f make vendor