.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1228-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1228 demo
grafico:
	./bin/ara1228 grafico assets/grafico.svg
serve:
	./bin/ara1228 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1228 grafico /tmp/ara1228-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1228-grafico-check.svg
	./bin/ara1228 demo > /dev/null
	./bin/ara1228 simulate exemplo/tarefas.json > /dev/null
clean:
	rm -f bin/.ara1228-bin
