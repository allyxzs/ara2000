.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2000-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara2000 demo
grafico:
	./bin/ara2000 grafico assets/grafico.svg
serve:
	./bin/ara2000 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2000 grafico /tmp/ara2000-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2000-grafico-check.svg
	./bin/ara2000 demo > /dev/null
	./bin/ara2000 scenario exemplo/entrada.json > /dev/null
clean:
	rm -f bin/.ara2000-bin
