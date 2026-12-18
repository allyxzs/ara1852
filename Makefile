.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1852-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1852 demo
grafico:
	./bin/ara1852 grafico assets/grafico.svg
serve:
	./bin/ara1852 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1852 grafico /tmp/ara1852-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1852-grafico-check.svg
	./bin/ara1852 demo > /dev/null
	./bin/ara1852 plan exemplo/legs.json > /dev/null
clean:
	rm -f bin/.ara1852-bin
