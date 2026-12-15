.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara545-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara545 demo

grafico:
	./bin/ara545 grafico assets/grafico.svg

serve:
	./bin/ara545 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara545 grafico /tmp/ara545-grafico-check.svg
	diff assets/grafico.svg /tmp/ara545-grafico-check.svg
	./bin/ara545 demo > /dev/null

clean:
	rm -f bin/.ara545-bin
