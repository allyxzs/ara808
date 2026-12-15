.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara808-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara808 demo

grafico:
	./bin/ara808 grafico assets/grafico.svg

serve:
	./bin/ara808 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara808 grafico /tmp/ara808-grafico-check.svg
	diff assets/grafico.svg /tmp/ara808-grafico-check.svg
	./bin/ara808 demo > /dev/null

clean:
	rm -f bin/.ara808-bin
