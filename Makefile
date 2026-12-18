.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1608-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1608 demo
grafico:
	./bin/ara1608 grafico assets/grafico.svg
serve:
	./bin/ara1608 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1608 grafico /tmp/ara1608-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1608-grafico-check.svg
	./bin/ara1608 demo > /dev/null
	./bin/ara1608 calculate exemplo/entrada.json > /dev/null
clean:
	rm -f bin/.ara1608-bin
