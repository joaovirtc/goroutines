# goroutines

Fiz esse código para praticar o uso de goroutines, canais (channels) e WaitGroup em Go.

A ideia principal foi simular duas tarefas assíncronas: uma enviando números e outra letras. Enquanto isso, uma terceira rotina fica responsável por consumir os dados recebidos de forma concorrente usando select.
