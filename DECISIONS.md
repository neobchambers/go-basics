1. Why does Library use a map and BankAccount use a slice?

In library/library.go, the Library struct uses map[string]Book because every book has a unique ID. This allows the program to find a book directly using its ID. In bank/bank.go, BankAccount uses a slice because transactions must be stored as a list in the order they happen.

2. Which method needs a pointer receiver?

The Deposit and Withdraw methods in bank/bank.go use pointer receivers. They must change the original BankAccount balance and transaction slice.

3. How does ListEmployees print different employee types?

In company/company.go, the Company struct stores employees in map[uint64]Employee. Employee is an interface with the GetDetails() string method. FullTimeEmployee and PartTimeEmployee both implement this method. ListEmployees calls GetDetails() without needing to know the concrete employee type. Go automatically executes the correct method for each employee.

4. How would you list books in the order they were added?

Currently, Library stores books in a map, and Go maps do not guarantee insertion order. I would add a slice of book IDs to the Library struct. The AddBook method would append a new ID to this slice after successfully adding a book. ListAvailableBooks would iterate through the ID slice and retrieve each book from the map. This would preserve insertion order while keeping fast lookup by ID.

5. What did you find during the checkpoint?

During the checkpoint my groupmates recommended adding more functions and also test every part of my code. I added error handling for duplicate book IDs in the Library exercise. I also checked that the Bank does not accept zero or negative deposits and does not allow withdrawals above the available balance. Finally, I tested the triangle calculation using sides 3, 4 and 5 and checked the employee details. The results came in positive, the program runs correctly.
