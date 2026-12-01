#!/usr/bin/env python3
"""Monta o HTML final do relatório a partir de relatorio.src.html.

- Gera o sumário a partir dos títulos (h1, h2 e h3 da classe "sec").
- Preenche os números de página com paginas.json, quando existir (ver build.sh).
- Escreve titulos.txt, que toc.swift usa para achar a página de cada título.
"""

import html
import json
import re
import sys
from pathlib import Path

PASTA = Path(__file__).parent
TITULO = re.compile(r'<h([123]) class="sec[^"]*" id="([^"]+)">(.*?)</h\1>', re.S)
NUMERO = re.compile(r"^(\d+(?:\.\d+)*)\s+(.*)$")


def texto_simples(trecho: str) -> str:
    """Remove marcação e espaços repetidos de um título."""
    return " ".join(html.unescape(re.sub(r"<[^>]+>", "", trecho)).split())


def linha_do_sumario(nivel: str, id_secao: str, titulo: str, pagina: str) -> str:
    achou = NUMERO.match(titulo)
    numero, texto = (achou.group(1), achou.group(2)) if achou else ("", titulo)

    return (
        f'<div class="toc-linha n{nivel}">'
        f'<span class="rotulo"><span class="num">{numero}</span><span>{html.escape(texto)}</span></span>'
        f'<span class="pontos"></span><span class="pg">{pagina}</span></div>'
    )


def main() -> None:
    fonte = (PASTA / "relatorio.src.html").read_text(encoding="utf-8")

    arquivo_paginas = PASTA / "paginas.json"
    paginas = json.loads(arquivo_paginas.read_text()) if arquivo_paginas.exists() else {}

    linhas = []
    titulos = []
    for nivel, id_secao, bruto in TITULO.findall(fonte):
        titulo = texto_simples(bruto)
        pagina = str(paginas.get(id_secao, "0"))

        linhas.append(linha_do_sumario(nivel, id_secao, titulo, pagina))
        titulos.append(f"{id_secao}|{titulo}")

    saida = fonte.replace("{{SUMARIO}}", "\n".join(linhas))
    (PASTA / "relatorio.html").write_text(saida, encoding="utf-8")
    (PASTA / "titulos.txt").write_text("\n".join(titulos) + "\n", encoding="utf-8")

    print(f"{len(titulos)} títulos no sumário", file=sys.stderr)


if __name__ == "__main__":
    main()
