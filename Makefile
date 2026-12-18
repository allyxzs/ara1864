.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1864-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1864 demo
grafico:
	./bin/ara1864 grafico assets/grafico.svg
serve:
	./bin/ara1864 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1864 grafico /tmp/ara1864-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1864-grafico-check.svg
	./bin/ara1864 demo > /dev/null
	./bin/ara1864 explore exemplo/dados.json > /dev/null
clean:
	rm -f bin/.ara1864-bin
