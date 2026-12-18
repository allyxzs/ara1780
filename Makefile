.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1780-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1780 demo
grafico:
	./bin/ara1780 grafico assets/grafico.svg
serve:
	./bin/ara1780 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1780 grafico /tmp/ara1780-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1780-grafico-check.svg
	./bin/ara1780 demo > /dev/null
	./bin/ara1780 analyze exemplo/sessao.json > /dev/null
clean:
	rm -f bin/.ara1780-bin
