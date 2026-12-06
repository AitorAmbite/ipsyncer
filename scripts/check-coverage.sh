#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
packages=$(go list ./... | paste -sd, -)
go test -covermode=atomic -coverpkg="$packages" -coverprofile=coverage.out ./...
awk '
    NR > 1 {
        block = $1
        statements[block] = $(NF - 1)
        if ($NF > 0) hit[block] = 1
    }
    END {
        for (block in statements) {
            total += statements[block]
            if (hit[block]) covered += statements[block]
        }
        if (!total) {
            print "El perfil no contiene sentencias."
            exit 1
        }
        printf("Cobertura global: %.2f%% (%d/%d sentencias). Mínimo: 80%%.\n",
            100 * covered / total, covered, total)
        if (covered * 100 < total * 80) exit 1
    }
' coverage.out
