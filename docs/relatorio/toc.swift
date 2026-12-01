import Foundation
import PDFKit

// Descobre em que página do PDF cada título aparece, para preencher o sumário.
//
// Uso: swift toc.swift relatorio-final.pdf titulos.txt
// Entrada: linhas "id|texto do título". Saída (stdout): JSON {"id": página}, com a
// página contada a partir da capa (a mesma contagem do número impresso).

func normalizar(_ texto: String) -> String {
    texto.split(whereSeparator: { $0.isWhitespace }).joined(separator: " ")
}

guard CommandLine.arguments.count == 3,
      let documento = PDFDocument(url: URL(fileURLWithPath: CommandLine.arguments[1])),
      let conteudo = try? String(contentsOfFile: CommandLine.arguments[2], encoding: .utf8) else {
    FileHandle.standardError.write(Data("uso: swift toc.swift relatorio.pdf titulos.txt\n".utf8))
    exit(1)
}

// Linhas de cada página, já normalizadas.
var paginas: [[String]] = []
for indice in 0..<documento.pageCount {
    let texto = documento.page(at: indice)?.string ?? ""
    paginas.append(texto.components(separatedBy: .newlines).map(normalizar).filter { !$0.isEmpty })
}

// A página do sumário é a primeira em que aparece o título "SUMÁRIO": a busca dos
// demais títulos começa depois dela, para não confundir com as próprias entradas do sumário.
let paginaDoSumario = paginas.firstIndex(where: { $0.contains("SUMÁRIO") }) ?? 0

var resultado: [String: Int] = [:]
for linha in conteudo.split(separator: "\n") {
    let partes = linha.split(separator: "|", maxSplits: 1).map(String.init)
    guard partes.count == 2 else { continue }

    let identificador = partes[0]
    let titulo = normalizar(partes[1])

    for indice in (paginaDoSumario + 1)..<paginas.count {
        let linhas = paginas[indice]
        // O título pode quebrar em duas linhas; compara uma e duas linhas seguidas.
        let achou = linhas.indices.contains { posicao in
            linhas[posicao] == titulo
                || (posicao + 1 < linhas.count && normalizar(linhas[posicao] + " " + linhas[posicao + 1]) == titulo)
        }
        if achou {
            resultado[identificador] = indice + 1
            break
        }
    }
}

let dados = try JSONSerialization.data(withJSONObject: resultado, options: [.sortedKeys])
print(String(data: dados, encoding: .utf8) ?? "{}")
