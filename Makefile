.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara886-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara886 demo

grafico:
	./bin/ara886 grafico assets/grafico.svg

serve:
	./bin/ara886 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara886 grafico /tmp/ara886-grafico-check.svg
	diff assets/grafico.svg /tmp/ara886-grafico-check.svg
	./bin/ara886 demo > /dev/null

clean:
	rm -f bin/.ara886-bin
