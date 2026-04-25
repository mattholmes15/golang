
Useful commands

```
go run main.go
go build
go mod init example-apple
gofmt -w .
```

### Main
- Think of main as the entrypoint of the go, where does it start
### Packages
- Different packages of software, similar to Python imprts
### Pointers
- Variable values are stored in memory
- Go needs to find the value in memory, find the memory address
- A pointer is a variable that points to the memory address of another variable
- Also known as special variables
- Concept in the C language - not in Java or JS though
- If a * is front of a type, e.g `*g`, then it points to the value of the address
	- Also known as dereferences
- Share the variable and update in multiple places, as opposed to copying the variable
- Frames are immutable
	- In each goroutine, there is a memory stack
	- There is also the concept of frames, e.g main frame, that act on per function
	- If a new function is called, the stack will allocate a new frame is created, and operates in that frame only
- Need to be careful with mutating the variable without intentending to
- Heaps
	- Compiler analyzes whats going on, and copies the address M to the heap
	- Costs performance though, as garbage collection is required
	- Anything in the stack is discarded once finished
### Arrays
- Fixed size
- Must be same type, unlike other languages
### Slices
- Not a fixed size, its dynamic
- Abstraction of an Array
- `[]string` - Array but without a size definition
- `append` function used
### For Loops

  Just For - not foreach etc

```

for true {}

```

```

for cats > 0 && len(dogs) < 50 {}

```
### Blank Identifier
- Identified as an underscore, e.g `_`, when a variable does not need to be used
### If Loops
- `break` common, to break the loop and exit
- `continue` - go to next iteration of loop
```

for _, cat := range cats {}

```
### Logical Operators
The usual, such as:

- `!` - NOT
- `&&` - AND
- `||` - OR
### Switch statement
- Similar to cases, e.g

```
switch city {
	case "New York":
	// Logic
	case "Singapore", "West End":
	// Logic
}
```

- Use this to execute logic based on the value of city, as opposed to using if else
- Evalutes cases from top to bottom

### Functions
Example:
```
func greetUsers(conferenceName string) {
	fmt.Printf("Welcome to our %v!\n", conferenceName)
}
```
- To return a value, just use return - in the function, you need to declare the type that's being returned though - for example
```
func colourOfCats(cat []string) []string { // Pass in slice cats, return slice
	// Logic here
	return jasper, opal
}

red, blue := colorOfCats()


```

### Package level variables
- Defined at the top, outside of all functions
- Must be declared like `var cat string = "Jasper"` - not with :=helper.
- Variables and Functions defined outside any function, can be accessed in all other files within the same package, e.g main
	- E.g a function in helper.go can be accessed via any other file in the same package

### Packages
- Packages can logically group the code according to different modules
	- You will need to import a package in order to use the functions inside it
- `module booking-app`
	- This is also the import path for all packages
- Need to explicitly export a function/variable for use in other language
	- E.g public, private, protected in java
	- In go you just need to CAPITALISE it

### Receivers
- A method that belongs to a type, like a struct
- If you want a function associated with that type only
- E.g, a format function
```
type cat struct {
	name string
}
func (c cat) format() string { // Receiver function
```
- Format is the function name
- cat is the receiver, e.g this is the type,

### Pointer Receivers
- Like a normal receiver, but instead of you copying the value, you change the original value in that frame
- For example, if you want to change the value inside the struct


### Variables Scope
- Local
	- Declaration within function
	- Within a block, e.g if/else
- Package
	- Within a package. e.g main or helper
- Global
	- Declare the variable using capitalised variables, used everywhere

### Map
- Map creation - done via `make(map[string]string)`
- Need to create the map first
- Can't mix data types as values, Golang specific
	- If we want to mix data types, then we can use `strconv.FormatUint(uint64(userTickets), 10)`
		- The 10 is for the base, e.g base10!
- `var bookings = make([]map[string]string, 0)` // Empty list of maps - dynamic, 0 is the initial size

### Struct
- Used for mixed data types
- Stands for structure
```
type UserData struct {
	FirstName string
	isCat bool
}
```
- Type - Creates a new type
- You can create a type based on every other data type
- Predefined structure of all properties - think object() in Terraform
- Similar to classes
- You can then select a property name - for example:
```
firstNames = append(firstNames, booking.firstName) //Select property from the struct
```
- A lot easier than maps!

### Concurrency
- Long running tasks
- sleep functions - stops the current thread, or *goroutine*
- Very simple to be concurrent in Go
- Just use `go`! - this starts a new goroutine

### Concurrency Synchronizing
- Wait for the other goroutines to finish, synchronize
- Main thread needs to wait for the other theads to start & finish
- Wait group achieves the above, e.g `var wg = sync.WaitGroup{}`
- `wg.Add(1)` - Sets the numner of goroutines
- wg.Wait() - Wait until counter is finished
- `wg.Done()` - Removes the thread

### Questions
- Multi threads - what is the performance of this?
- Why does Kubernetes use go
- Any equivalent of goroutines in Python?
- Protecting the main thread execution?
- Generate a really simple Kubernetes control loop and explain clearly what it does

### Other
- Variable names should be camelCase
- Const values cannot be changed
- Big advantage of go is that mistakes are seen at compile time, not at run time, making it very useful to catch bugs
- Statically typed language
- `uInt` - Unsigned Integers, so only positive ones
- Bitsize - 8, 16, 12, 64 - Allow control over the memory size
- In go, you can return multiple values, unlike other languages
- Goroutines use less memory than threads, so less overhead
	- Green Thread - abstraction of an actual thread, called a goroutine
	- So, not interacting with the low level OS threads
	- Cheaper & lightweight
	- Threads cant communicate easily
	- Whereas, goroutines can use **channels** so that goroutines can talk to one another