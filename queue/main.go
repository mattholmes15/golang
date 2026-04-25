package main

import "fmt"


type Queue struct {
	items []int
}

func (q *Queue) Enqueue(i int){
	q.items = append(q.items, i)
}

func (q *Queue) Dequeue() int {
	removeItem := q.items[0]
	q.items = q.items[1:]
	return removeItem

}

func main() {
	myQueue := Queue{}
	fmt.Println(myQueue)
	myQueue.Enqueue(5)
	myQueue.Enqueue(10)
	fmt.Println(myQueue)
	myQueue.Dequeue()
	fmt.Println(myQueue)
}