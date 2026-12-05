# Log Analyzer

CLI em Go para visualizar arquivos de log no terminal.

## Uso

```sh
go run ./cmd/log caminho/para/arquivo.log
go run ./cmd/log caminho/para/arquivo.log --fatal
go run ./cmd/log --error --warn caminho/para/arquivo.log
```

As flags de nível podem aparecer antes ou depois do arquivo. Opções disponíveis: `--fatal`, `--error`, `--warn`, `--info`, `--debug` e `--others`. É possível combinar várias flags; nesse caso, são exibidos registros de qualquer nível selecionado. `--others` inclui TRACE, SUCCESS, níveis desconhecidos e registros sem nível.

Em um terminal interativo, use as setas para navegar, PageUp/PageDown para avançar uma página e `q` para sair. Cada registro recebe um ID sequencial antes do timestamp. Pressione `/` para buscar: a lista e os contadores por nível são atualizados enquanto você digita; a busca restringe os resultados das flags. Pressione Enter para manter o filtro, Esc para limpá-lo e Backspace para apagar o último caractere. Para gerar saída simples sem cores, redirecione a saída:

A interface organiza os contadores em células no topo e separa os registros com divisórias horizontais. Mensagens longas são quebradas dentro da linha do registro. Os contadores mostram FATAL, ERROR, WARN, INFO, DEBUG e OUTROS; OUTROS agrupa TRACE, SUCCESS, níveis desconhecidos e registros sem nível.

```sh
go run ./cmd/log caminho/para/arquivo.log > registros.txt
```

Para compilar o executável com o nome `log`:

```sh
go build -o log ./cmd/log
./log caminho/para/arquivo.log
```

## Formatos reconhecidos

- Logs Fabric/Minecraft no formato `[hora] [thread/LEVEL] (logger): mensagem` (o logger é opcional).
- Linhas com timestamp ISO 8601, nível e mensagem, por exemplo `2026-12-05T14:32:07-03:00 INFO serviço iniciado`.

Linhas seguintes que não iniciam outro registro são anexadas à mensagem anterior, preservando stack traces e outros conteúdos multilinha. Como o formato Fabric do exemplo não inclui a data, a interface mostra apenas a hora nesse caso. Para timestamps ISO 8601, o dia da semana aparece em português e o fuso horário original é preservado.

## Cores na interface interativa

FATAL/CRITICAL em roxo, ERROR em vermelho, WARN em amarelo, INFO em verde, DEBUG em azul claro, TRACE em cinza e SUCCESS em verde. Níveis desconhecidos são preservados e apresentados em tom neutro. A saída redirecionada não contém códigos de cor.
