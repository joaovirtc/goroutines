package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
    var waitGroup sync.WaitGroup
    waitGroup.Add(1)

    numCh := make(chan int)
    letterCh := make(chan string)

    go func(wg *sync.WaitGroup) {
        defer wg.Done()
        var innerWg sync.WaitGroup
        innerWg.Add(2)

        // Goroutine para enviar números
        go func() {
            defer innerWg.Done()
            for i := 1; i <= 5; i++ {
                numCh <- i
                time.Sleep(200 * time.Millisecond)
            }
            close(numCh)
        }()

        // Goroutine para enviar letras
        go func() {
            defer innerWg.Done()
            for c := 'A'; c <= 'E'; c++ {
                letterCh <- string(c)
                time.Sleep(300 * time.Millisecond)
            }
            close(letterCh)
        }()

        innerWg.Wait()
        fmt.Println("As duas tarefas terminaram")
    }(&waitGroup)

    // Consumidor usando select para ler dos dois canais
    done := make(chan struct{})
    go func() {
        for numCh != nil || letterCh != nil {
            select {
            case n, ok := <-numCh:
                if ok {
                    fmt.Println("Número recebido:", n)
                } else {
                    numCh = nil
                }
            case l, ok := <-letterCh:
                if ok {
                    fmt.Println("Letra recebida:", l)
                } else {
                    letterCh = nil
                }
            }
        }
        close(done)
    }()

    waitGroup.Wait()
    <-done
    fmt.Println("Programa finalizado")
}