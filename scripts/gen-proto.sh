#!/usr/bin/env bash
set -euo pipefail

PROTOC=/home/linuxbrew/.linuxbrew/bin/protoc
export PATH="$HOME/go/bin:$PATH"

PROTO_FILES=(
  proto/service.proto
  proto/pb/protos/commands.proto
  proto/pb/protos/events.proto
  proto/pkg/lib/pb/model/protos/models.proto
  proto/pkg/lib/pb/model/protos/localstore.proto
)

mkdir -p gen

M_OPTS=(
  "Mservice.proto=github.com/dariy/anytype-tui/gen/service"
  "Mpb/protos/commands.proto=github.com/dariy/anytype-tui/gen/pb"
  "Mpb/protos/events.proto=github.com/dariy/anytype-tui/gen/pb"
  "Mpkg/lib/pb/model/protos/models.proto=github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
  "Mpkg/lib/pb/model/protos/localstore.proto=github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
  "module=github.com/dariy/anytype-tui/gen"
)

M_STR=$(printf ",%s" "${M_OPTS[@]}")
M_STR="${M_STR:1}"  # strip leading comma

"$PROTOC" \
  -I proto/ \
  "--go_out=gen/" \
  "--go_opt=${M_STR}" \
  "--go-grpc_out=gen/" \
  "--go-grpc_opt=${M_STR}" \
  "${PROTO_FILES[@]}"
