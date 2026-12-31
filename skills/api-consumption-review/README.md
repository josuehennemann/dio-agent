# Consumo seguro de API

Revisa se o **seu** código confia demais em uma API externa.

## Por que existe

É comum validar o que o usuário digita e aceitar sem conferir o que um parceiro responde. Se esse parceiro for invadido, o ataque chega pela porta de confiança. O OWASP trata disso no item [API10:2023](https://owasp.org/API-Security/editions/2023/en/0xaa-unsafe-consumption-of-apis/), que costuma ser só uma linha nas listas de revisão.

## O que ela faz

1. Pergunta o contexto: o que a API decide, que dados você envia, para onde vai a resposta.
2. Segue a chamada da ida à volta: credencial, canal, redirecionamento, limites, resposta, destino e falha.
3. Entrega cada falha no mesmo formato, com impacto, probabilidade e severidade.
4. Conduz a correção com dicas e pede um teste que prove o resultado.

## O que ela não faz

Não testa a API do parceiro nem envia requisições a ela.

## Experimente

Com o projeto aberto no harness:

> Revise a segurança do cliente de API em `lab/cmd/api-vulnerable`.

Depois compare com `lab/cmd/api-secure`. Para ver os ataques acontecendo, siga o [laboratório](../../lab/README.md).

O roteiro que o agente segue está em [SKILL.md](SKILL.md).
