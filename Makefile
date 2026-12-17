.PHONY: interoperability

interoperability:
	GOWORK=auto go -C interoperability test ./...
