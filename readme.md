// Online Go compiler to run Golang program online
// Print "Try programiz.pro" message

package main
import "fmt"

type Student struct {
    name string
    age int
    attendance bool
}

//maps literal 


func main() {
  var a string= "first value"
  fmt.Println(a)
  swap := &a 
  *swap = "changed"
  fmt.Println(a)
  
  myarray := []int {1,23,4,5,6,7}
  for _,value :=  range myarray {
      fmt.Println(value)
  }
  
   firstStudent := Student{
      name:     "Brijesh",
      age:       18,
      attendance:  true,
  }
  
  secondStudent := Student {
      name:   "Pavan",
      age:   30,
      attendance : false,
      
  }
//   firstStudent := Student{
//     name:       "Brijesh",
//     age:        18,
//     attendance: true,
// }
  fmt.Println(firstStudent)
  fmt.Println(secondStudent)
  
  beerPrice := map[string]int{
    "kingfisher" :200,
    "bira" : 120,
    "brocode": 300,
}

vodkaPrice := make(map[string]int)
vodkaPrice["bacardi"] = 200


for name,prices := range beerPrice {
    fmt.Println(name , prices)
}

vodkaPrice["bacardi"] = 250
fmt.Println(vodkaPrice["bacardi"])
  
  
}