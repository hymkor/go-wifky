ifeq ($(OS),Windows_NT)
    SHELL=CMD.EXE
    EXE=.exe
    RM=del
else
    RM=rm
    EXE=
endif
GOBIN?=$(shell go env GOBIN)

LIST=indexpage stamp wifky2md wifky2fs mdlint joinarticles
EXES=$(foreach NAME,$(LIST),$(NAME)$(EXE))
INSTALLED=$(foreach NAME,$(LIST),$(GOBIN)/$(NAME)$(EXE))

all: $(EXES)
install : $(INSTALLED)

$(GOBIN)/joinarticles$(EXE) : joinarticles$(EXE)
	go install ./cmd/joinarticles

$(GOBIN)/mdlint$(EXE) : mdlint$(EXE)
	go install ./cmd/mdlint

$(GOBIN)/indexpage$(EXE) : indexpage$(EXE)
	go install ./cmd/indexpage

$(GOBIN)/stamp$(EXE) : stamp$(EXE)
	go install ./cmd/stamp

$(GOBIN)/wifky2fs$(EXE) : wifky2fs$(EXE)
	go install ./cmd/wifky2fs

$(GOBIN)/wifky2md$(EXE) : wifky2md$(EXE)
	go install ./cmd/wifky2md

joinarticles$(EXE) : $(wildcard cmd/joinarticles/*.go)
	go fmt ./cmd/joinarticles
	go build ./cmd/joinarticles

mdlint$(EXE) : $(wildcard cmd/mdlint/*.go internal/utils/*.go)
	go fmt ./cmd/mdlint
	go build ./cmd/mdlint

indexpage$(EXE) : $(wildcard cmd/indexpage/*.go)
	go fmt ./cmd/indexpage
	go build ./cmd/indexpage

stamp$(EXE) : $(wildcard cmd/stamp/*.go)
	go fmt ./cmd/stamp
	go build ./cmd/stamp

wifky2fs$(EXE) : $(wildcard cmd/wifky2fs/*.go wifky2fs/*.go wifky2md/*.go internal/utils/*.go)
	go fmt ./cmd/wifky2fs ./wifky2fs
	go build $(GOOPT) ./cmd/wifky2fs

wifky2md$(EXE) : $(wildcard cmd/wifky2md/*.go wifky2md/*.go internal/utils/*.go)
	go fmt ./cmd/wifky2md ./wifky2md
	go build ./cmd/wifky2md

test:
	go test ./wifky2md
	go test ./wifky2fs

clean:
	$(RM) $(EXES)
