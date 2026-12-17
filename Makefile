.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1280-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1280 demo
grafico:
	./bin/ara1280 grafico assets/grafico.svg
serve:
	./bin/ara1280 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1280 grafico /tmp/ara1280-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1280-grafico-check.svg
	./bin/ara1280 demo > /dev/null
	./bin/ara1280 plan exemplo/reunioes.json > /dev/null
clean:
	rm -f bin/.ara1280-bin
