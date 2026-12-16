.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara960-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara960 demo

grafico:
	./bin/ara960 grafico assets/grafico.svg

serve:
	./bin/ara960 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara960 grafico /tmp/ara960-grafico-check.svg
	diff assets/grafico.svg /tmp/ara960-grafico-check.svg
	./bin/ara960 demo > /dev/null
	./bin/ara960 calibrar exemplo/calibracao.json > /dev/null

clean:
	rm -f bin/.ara960-bin
