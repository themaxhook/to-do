package main
 import("fmt"
 "encoding/json"
  "net/http"
  "strings"
)

type User struct {
	UserName string `json:"username"`
}
type Task struct {
	Title string `json:"title"`
	Status bool `json:"status"`
}
//creating a global map to store all users 
var hash = make(map[string][]Task)  



func greet(w http.ResponseWriter, r *http.Request){
	   if r.URL.Path != "/" {
        http.Error(w, "Not Found", 404)
        return;
    }
fmt.Fprintf(w, "hellow working 🚀")
}
func createUser(w http.ResponseWriter, r *http.Request){
	//is data in correct form
	var user User;
	err:=json.NewDecoder(r.Body).Decode(&user);//Take JSON from request body → convert it → store in user struct
	if err!=nil {
		http.Error(w, "Invalid Json", http.StatusBadRequest);//if not in correct form return error
		return;
	}
	//data in correct form and now check username unique or not
	_, ok:=hash[user.UserName] 
	if !ok {//ok == false means new user doesnot exist
		//create user
		hash[user.UserName]=[]Task{};
		fmt.Fprintf(w, "Successfully added !");
	} else {// already exist
		//res is username already taken
		fmt.Fprintf(w, "Username already taken!");
	}
	//if unique continue..
	//else already exists
}
func createTask(w http.ResponseWriter, r *http.Request){
	path:=r.URL.Path;
	parts:=strings.Split(path, "/");

	if r.Method != "POST" {
    http.Error(w, "Method not allowed", 405)
    return
    }

	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest);//safe check to prevent index out of bound
		return;
	}// /user/{username}/task
	username:=parts[2]
	var task Task;
	err:=json.NewDecoder(r.Body).Decode(&task);//task is coming from req.body
	if err!=nil {
		http.Error(w, "Invalid Json", http.StatusBadRequest);//if not in correct form return error
		return;
	}

	_, ok := hash[username]//check user exists or not
    if !ok {
    http.Error(w, "User not found", http.StatusNotFound);
    return;
}
	hash[username]=append(hash[username], task);
	fmt.Fprintf(w, "task created!");
}
func listAccess(w http.ResponseWriter, r *http.Request){
	//very firstly we need to check url /user/{username}/access
	path:=r.URL.Path;
	parts:=strings.Split(path, "/");

	if r.Method != "GET" {
    http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    return
    }//method must be get only

	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest);//safe check to prevent index out of bound
		return;
	}
	username:=parts[2];
	value, ok:=hash[username];
	if !ok {
		  http.Error(w, "User not found", http.StatusNotFound);
          return;
	}
	w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(value)
}
func routeHandler(w http.ResponseWriter, r *http.Request){
    if strings.HasSuffix(r.URL.Path, "/task"){
		createTask(w, r);
	} else if strings.HasSuffix(r.URL.Path, "/access") {
		listAccess(w, r);
	} else{
		http.Error(w,"Invalid endpoint", 404);
	}
}
func main(){
	http.HandleFunc("/", greet);
	http.HandleFunc("/user", createUser);
	http.HandleFunc("/user/", routeHandler);//extra / refers to dynamic routing
	fmt.Println("Server started at 8000");
	http.ListenAndServe(":8000", nil);
 }