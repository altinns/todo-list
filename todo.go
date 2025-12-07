package main

import (
	
	"fmt"
)

func main(){

todolist:=make(map[string]string)
var name string
var description string
var modify string
var remove string
start:
fmt.Println("to do list \n instead of spaces use - or _")

list:
for item:=range todolist{

	fmt.Println(item,":",todolist[item])
}

fmt.Println("add/remove or list")
fmt.Scanln(&modify)

if modify=="add"{
fmt.Println("add name of to do:")
fmt.Scanln(&name)
fmt.Println("add  to do:")
fmt.Scanln(&description)
todolist[name]=description

}
 if modify=="remove"{
	goto list 
	fmt.Println("enter name of todo ")
	fmt.Scanln(&remove)
delete(todolist,remove)	
}
if modify=="list"{
    goto list 
	}else {
		fmt.Println("you wrote wrong command")
	}
goto start








}