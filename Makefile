.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara608-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara608 demo

grafico:
	./bin/ara608 grafico assets/grafico.svg

serve:
	./bin/ara608 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara608 grafico /tmp/ara608-grafico-check.svg
	diff assets/grafico.svg /tmp/ara608-grafico-check.svg
	./bin/ara608 demo > /dev/null

clean:
	rm -f bin/.ara608-bin
