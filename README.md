# goroutines

Este projeto demonstra o uso de goroutines, canais e sync.WaitGroup em Go para realizar tarefas concorrentes com sincronização.

O programa executa duas tarefas simultaneamente:

Envio de números de 1 a 5.

Envio de letras de A a E.

Enquanto isso, uma terceira goroutine consome os dados de ambos os canais de forma assíncrona usando select.
