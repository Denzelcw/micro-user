PROTO_ROOT=.
DOCKER_IMAGE=proto-builder

.PHONY: docker-build gen clean

docker-build:
	docker build --network=host -t $(DOCKER_IMAGE) .

gen: docker-build
	docker run --rm -v $(abspath $(PROTO_ROOT)):/app $(DOCKER_IMAGE) \
	sh -c '\
	  set -e; \
	  for dir in account pagination auth gateway transaction; do \
	    echo ">> Processing $$dir"; \
	    mkdir -p /app/$$dir/go; \
	    cd /app/$$dir; \
	    for file in *.proto; do \
	      if [ ! -f "$$file" ]; then \
	        echo "   No .proto files found in $$dir, skipping..."; \
	        continue; \
	      fi; \
	      echo "   Generating $$dir/$$file"; \
	      protoc \
	        -I . \
	        -I /app \
	        -I /usr/local/include/googleapis \
	        --go_out=go \
	        --go_opt=paths=source_relative \
	        --go-grpc_out=go \
	        --go-grpc_opt=paths=source_relative \
	        $$file; \
	    done; \
	  done \
	'

clean:
	find account pagination auth gateway transaction -type d -name go -exec rm -rf {} +