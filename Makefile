.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1688-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1688 demo
grafico:
	./bin/ara1688 grafico assets/grafico.svg
serve:
	./bin/ara1688 serve
assets:
	python3 tools/make_assets.py
check: test
	cp assets/grafico.svg .grafico.before
	./bin/ara1688 grafico assets/grafico.svg
	diff .grafico.before assets/grafico.svg
	rm -f .grafico.before
	./bin/ara1688 demo > /dev/null
	./bin/ara1688 calc exemplo/entrada.json > /dev/null
clean:
	rm -f bin/.ara1688-bin
