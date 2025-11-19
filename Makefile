
BINARY_NAME=dbscript

# for me I do place it in the config folder for easy linking and 
# to just have everythign in a single place
OUTPUT_DIR=$(HOME)/.config/helpers_script/bin 

.PHONY: build install run clean

build:
	go build -o $(BINARY_NAME) .

install:
	mkdir -p $(OUTPUT_DIR)
	go build -o $(OUTPUT_DIR)/$(BINARY_NAME) .

run: build
	./$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)
