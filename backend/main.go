package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Product struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgUrl      string  `json:"imgurl"`
}

var productList []Product

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "plz send a get request", 400)
		return
	}
	encoder := json.NewEncoder(w)
	encoder.Encode(productList)
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(200)
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Headers","Content-Type")

	if r.Method != http.MethodPost {
		http.Error(w,"plz send post request",400)
		return
	}

	var newProduct Product

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)

	if err != nil {
		fmt.Println(err)
		http.Error(w, "plz send a valid json",400)
		return
	}
	newProduct.ID = len(productList) + 1
	productList = append(productList, newProduct)

	encoder := json.NewEncoder(w)
	encoder.Encode(newProduct)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/create-product",postHandler)

	fmt.Println("server running at port : 8080")
	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		fmt.Println("error starting server : ", err)
	}
}
func init() {
	prd1 := Product{
		ID:          1,
		Title:       "Syltherine",
		Description: "Stylish cafe chair",
		Price:       2500.00,
		ImgUrl:      "https://imgs.search.brave.com/nHdooxjHg-upMknLtzmVE6HSQMBUDOTrn7EyCQlDCMA/rs:fit:860:0:0:0/g:ce/aHR0cHM6Ly9uaWNr/ZXlrZWhvZS5jb20v/Y2RuL3Nob3AvZmls/ZXMvTmlja2V5S2Vo/b2UtQXByaWw0dGgy/MDI1LTUwOTQ1LTEw/LVVuZGVyMy41TUIu/anBnP3Y9MTc0NDcz/MzkxMQ",
	}
	prd2 := Product{
		ID:          2,
		Title:       "Esthetician Chair",
		Description: "Comfortable low back chair",
		Price:       3500.00,
		ImgUrl:      "https://imgs.search.brave.com/sLlcMTsQ0Cu97jr_QfqDfPDWl_Olz89w8tj61PCOn5o/rs:fit:860:0:0:0/g:ce/aHR0cHM6Ly9za2lu/YWN0LmNvbS9jZG4v/c2hvcC9maWxlcy9j/b21mb3J0YWJsZS1l/c3RoZXRpY2lhbi1j/aGFpci10YXVwZTIu/anBnP3Y9MTczOTMx/NDA1NyZ3aWR0aD00/MTI4",
	}
	prd3 := Product{
		ID:          3,
		Title:       "PSD Sofa",
		Description: "Grey asthetic sofa",
		Price:       87990.00,
		ImgUrl:      "https://imgs.search.brave.com/oToZNlu1fhCOhoH-BSCxWgvCBbxUs9WLaSx0An8PL_A/rs:fit:860:0:0:0/g:ce/aHR0cHM6Ly9pbWcu/ZnJlZXBpay5jb20v/ZnJlZS1wc2Qvdmll/dy1zb2ZhLWludGVy/aW9yLWRlc2lnbi1k/ZWNvcl8yMy0yMTUx/NzcyODE1LmpwZz9z/ZW10PWFpc19oeWJy/aWQmdz03NDA",
	}
	prd4 := Product{
		ID:          4,
		Title:       "Almirah",
		Description: "Best storage with asthetic looks",
		Price:       65000.00,
		ImgUrl:      "https://imgs.search.brave.com/KqVndxdUSo_-ktYn4_Q12L5VT_JZVV7Pwx_KhBJwSac/rs:fit:860:0:0:0/g:ce/aHR0cHM6Ly9maXRt/ZW50Y3JhZnQuY29t/L2Nkbi9zaG9wL2Zp/bGVzL0FsbWlyYWgt/MDIuanBnP3Y9MTcz/OTQxOTQwMyZ3aWR0/aD0zNjA",
	}
	productList = append(productList, prd1)
	productList = append(productList, prd2)
	productList = append(productList, prd3)
	productList = append(productList, prd4)
}
