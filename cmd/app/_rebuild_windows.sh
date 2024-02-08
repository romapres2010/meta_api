export APP=app.exe
export GOOS=windows
export COMMIT=$(git rev-parse --short HEAD)
export BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')
export VERSION=$(cat ../../deploy/version)
CGO_ENABLED=0 GOOS=${GOOS} go build -v -a -ldflags "-X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildTime=${BUILD_TIME}" -o bin/${GOOS}/${APP} 
