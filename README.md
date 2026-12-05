# Log Analyzer

CLI em Go para visualizar arquivos de log no terminal.

## Uso

```sh
go run . example.log
```

Em um terminal interativo, use as setas para navegar, PageUp/PageDown para avançar uma página e `q` para sair. Para gerar saída simples sem cores, redirecione a saída:

```sh
go run . example.log > registros.txt
```

Para compilar o executável com o nome `log`:

```sh
go build -o log .
./log example.log
```

## Formatos reconhecidos

- Logs Fabric/Minecraft no formato `[hora] [thread/LEVEL] (logger): mensagem` (o logger é opcional).
- Linhas com timestamp ISO 8601, nível e mensagem, por exemplo `2026-12-05T14:32:07-03:00 INFO serviço iniciado`.

Linhas seguintes que não iniciam outro registro são anexadas à mensagem anterior, preservando stack traces e outros conteúdos multilinha. Como o formato Fabric do exemplo não inclui a data, a interface mostra apenas a hora nesse caso. Para timestamps ISO 8601, o dia da semana aparece em português e o fuso horário original é preservado.

## Cores na interface interativa

FATAL/CRITICAL em roxo, ERROR em vermelho, WARN em amarelo, INFO em verde, DEBUG em azul claro, TRACE em cinza e SUCCESS em verde. Níveis desconhecidos são preservados e apresentados sem cor. A saída redirecionada não contém códigos de cor.
