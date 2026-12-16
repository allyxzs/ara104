.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara104-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara104 demo

grafico:
	./bin/ara104 grafico assets/grafico.svg

serve:
	./bin/ara104 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara104 grafico /tmp/ara104-grafico-check.svg
	diff assets/grafico.svg /tmp/ara104-grafico-check.svg
	./bin/ara104 demo > /dev/null
	./bin/ara104 analisar exemplo/entrada.json > /dev/null

clean:
	rm -f bin/.ara104-bin
