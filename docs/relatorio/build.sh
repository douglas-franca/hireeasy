#!/bin/bash
# Gera relatorio-final.pdf a partir de relatorio.src.html e abnt.css.
#
# Usa o Google Chrome para imprimir o HTML em PDF (A4, margens da ABNT). O sumário
# precisa dos números reais das páginas, que só são conhecidos depois de imprimir:
# por isso o PDF é gerado, as páginas são medidas e o sumário é preenchido de novo,
# até os números pararem de mudar.
set -euo pipefail

cd "$(dirname "$0")"

CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
SAIDA="$PWD/relatorio-final.pdf"

if [ ! -x "$CHROME" ]; then
  echo "Google Chrome não encontrado. Defina CHROME com o caminho do executável." >&2
  exit 1
fi

rm -f paginas.json
estavel=0

for tentativa in 1 2 3 4; do
  python3 montar.py

  "$CHROME" --headless=new --disable-gpu --no-pdf-header-footer \
    --print-to-pdf="$SAIDA" "file://$PWD/relatorio.html" >/dev/null 2>&1

  swift toc.swift "$SAIDA" titulos.txt > paginas.novo.json

  if [ -f paginas.json ] && cmp -s paginas.json paginas.novo.json; then
    estavel=1
    break
  fi

  mv paginas.novo.json paginas.json
done

rm -f paginas.novo.json

if [ "$estavel" -ne 1 ]; then
  echo "Aviso: os números do sumário não estabilizaram." >&2
fi

echo "PDF gerado em $SAIDA"
