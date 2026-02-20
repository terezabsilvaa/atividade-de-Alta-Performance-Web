package main

import "fmt"

/*
RESPOSTAS DO DIAGNÓSTICO:

1. Escalabilidade: O sistema falhou depois de absorver o volume de requisições.
   Por mais não tenha caído totalmente, a degradação extrema da performance
   mostrou que a infraestrutura ou o design não escalaram com a demanda.

2. Confiabilidade: ocorreu uma falha funcional crítica. O sistema deixou de ser
   seguro e previsível ao expor dados de terceiros. A confiabilidade garante
   que o sistema execute a tarefa certa, da melhor forma, mesmo em condições adversas.

3. Manutenibilidade: A dificuldade em aplicar correções rápidas devido a
   complexidade e falta de documentação é um sintoma direto de baixa manutenibilidade.
   Isso aumenta o "Technical Debt" (Dívida Técnica) e impede a evolução do software.
*/

func main() {

	fmt.Println("Ambiente configurado por: Tereza Ana")
	fmt.Println("Partiu Carnaval, mas com o mindset de Alta Performance!")
}
