PROTO_ROOT=.
DOCKER_IMAGE=proto-builder

.PHONY: docker-build gen clean

docker-build:
	docker build --network=host -t $(DOCKER_IMAGE) .

gen: docker-build
	docker run --rm -v $(abspath $(PROTO_ROOT)):/app -w /app $(DOCKER_IMAGE) \
	sh -c '\
	  set -e; \
	  for dir in account pagination auth gateway transaction; do \
	    files=$$(ls $$dir/*.proto 2>/dev/null || true); \
	    if [ -z "$$files" ]; then \
	      echo ">> $$dir: no .proto files, skipping"; \
	      continue; \
	    fi; \
	    echo ">> Processing $$dir"; \
	    for file in $$files; do \
	      echo "   Generating $$file"; \
	      protoc \
	        -I . \
	        -I /usr/local/include/googleapis \
	        --go_out=. --go_opt=module=contracts \
	        --go-grpc_out=. --go-grpc_opt=module=contracts \
	        $$file; \
	    done; \
	  done \
	'

clean:
	find account pagination auth gateway transaction -type d -name go -exec rm -rf {} +