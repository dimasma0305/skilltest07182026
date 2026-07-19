package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

const startingBalance = 100
const maxReservations = 32

var flag string
var orderSequence atomic.Uint64
var upgrader websocket.Upgrader

var productList = []product{
	{ID: "standard-relay", Name: "Standard relay", Price: 60, Refundable: true},
	{ID: "priority-recovery", Name: "Priority recovery", Price: 150, Refundable: false, ReturnsProof: true},
}

var products = map[string]product{
	"standard-relay":    productList[0],
	"priority-recovery": productList[1],
}

var accounts = struct {
	sync.RWMutex
	values map[string]*account
}{values: make(map[string]*account)}

type product struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Price        int    `json:"price"`
	Refundable   bool   `json:"refundable"`
	ReturnsProof bool   `json:"-"`
}

type reservation struct {
	ID         string
	ProductID  string
	Product    string
	Price      int
	Refundable bool
	Status     string
}

type reservationView struct {
	ID         string `json:"id"`
	ProductID  string `json:"product_id"`
	Product    string `json:"product"`
	Price      int    `json:"price"`
	Refundable bool   `json:"refundable"`
	Status     string `json:"status"`
}

type account struct {
	mu         sync.Mutex
	balance    int
	pending    int
	orders     map[string]*reservation
	requestIDs map[string]struct{}
}

type clientMessage struct {
	Action    string `json:"action"`
	RequestID string `json:"request_id"`
	ProductID string `json:"product_id"`
	OrderID   string `json:"order_id"`
	Quantity  int    `json:"quantity"`
}

type serverMessage struct {
	Status   string            `json:"status"`
	Message  string            `json:"message,omitempty"`
	Balance  int               `json:"balance"`
	Order    *reservationView  `json:"order,omitempty"`
	Orders   []reservationView `json:"orders,omitempty"`
	Products []product         `json:"products,omitempty"`
	Proof    string            `json:"proof,omitempty"`
}

type sessionResponse struct {
	Token    string    `json:"token"`
	Balance  int       `json:"balance"`
	Products []product `json:"products"`
}

func main() {
	injectedFlag, ok := os.LookupEnv("RSCTF_FLAG")
	if !ok {
		panic("RSCTF_FLAG must be set")
	}
	if err := os.Unsetenv("RSCTF_FLAG"); err != nil {
		panic(err)
	}
	flag = strings.TrimSpace(injectedFlag)
	if flag == "" {
		panic("RSCTF_FLAG must be nonempty")
	}

	http.HandleFunc("/", home)
	http.HandleFunc("/api/catalog", catalog)
	http.HandleFunc("/api/session", createSession)
	http.HandleFunc("/ws", socket)

	server := &http.Server{
		Addr:              ":1337",
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Socket Split | Northstar Dispatch</title>
<style>
:root{color-scheme:dark;font:16px system-ui;background:#17191c;color:#f4f1e8}
body{margin:0}header{padding:1rem 2rem;border-bottom:1px solid #494c50;color:#f2ad3d;font-weight:700;letter-spacing:.08em}
main{max-width:820px;margin:3rem auto;padding:0 1.25rem}section{background:#22252a;border:1px solid #494c50;border-radius:8px;padding:1.25rem;margin:1rem 0}
button,input{font:inherit;padding:.65rem .8rem;border-radius:5px;border:1px solid #777;background:#30343a;color:#fff}button{cursor:pointer}button:hover{border-color:#f2ad3d}
.skip-link{position:absolute;left:1rem;top:-4rem;background:#f2ad3d;color:#17191c;padding:.65rem .8rem;z-index:2}.skip-link:focus{top:1rem}
button:focus-visible,input:focus-visible,.skip-link:focus-visible{outline:3px solid #f2ad3d;outline-offset:3px}
.products{display:grid;grid-template-columns:1fr 1fr;gap:1rem}.balance{font-size:1.25rem}pre{min-height:8rem;white-space:pre-wrap;background:#111315;padding:1rem;border-radius:5px}
@media(max-width:620px){.products{grid-template-columns:1fr}}
</style>
</head>
<body>
<a class="skip-link" href="#main-content">Skip to main content</a>
<header>NORTHSTAR RANGE / DISPATCH</header>
<main id="main-content">
<h1>Relay reservation console</h1>
<p>Open an isolated training account, reserve capacity, or cancel a refundable reservation. Commands travel over the live dispatch socket.</p>
<section>
<button id="open" type="button">Open training account</button>
<p class="balance">Credits: <strong id="balance" aria-live="polite">not connected</strong></p>
</section>
<div class="products">
<section><h2>Standard relay</h2><p>60 credits. Refundable before dispatch.</p><button type="button" data-product="standard-relay" disabled>Reserve standard relay</button></section>
<section><h2>Priority recovery</h2><p>150 credits. Includes the assessment proof.</p><button type="button" data-product="priority-recovery" disabled>Reserve priority recovery</button></section>
</div>
<section>
<h2>Cancellation</h2>
<label for="order">Reservation ID</label>
<input id="order" name="order" autocomplete="off">
<button id="cancel" type="button" disabled>Cancel reservation</button>
</section>
<section><h2>Dispatch log</h2><pre id="log" role="log" aria-live="polite">No account is open.</pre></section>
</main>
<script>
let socket;
const openButton = document.getElementById('open');
const log = document.getElementById('log');
const balance = document.getElementById('balance');
const controls = [...document.querySelectorAll('[data-product]'), document.getElementById('cancel')];
function requestID(){return crypto.randomUUID()}
function send(message){message.request_id=requestID();socket.send(JSON.stringify(message))}
function record(message){
  log.textContent=JSON.stringify(message,null,2)+'\n\n'+log.textContent;
  if(Number.isInteger(message.balance)) balance.textContent=message.balance;
}
openButton.addEventListener('click',async()=>{
  openButton.disabled=true;
  try {
    const response=await fetch('/api/session',{method:'POST'});
    const session=await response.json();
    const scheme=location.protocol==='https:'?'wss':'ws';
    socket=new WebSocket(scheme+'://'+location.host+'/ws?token='+session.token);
    socket.addEventListener('open',()=>{controls.forEach(control=>control.disabled=false);send({action:'snapshot'})});
    socket.addEventListener('message',event=>record(JSON.parse(event.data)));
    socket.addEventListener('error',()=>record({status:'error',message:'WebSocket connection failed'}));
  } catch (error) {
    record({status:'error',message:'Account creation failed'});
    openButton.disabled=false;
  }
});
document.querySelectorAll('[data-product]').forEach(button=>button.addEventListener('click',()=>send({action:'order',product_id:button.dataset.product,quantity:1})));
document.getElementById('cancel').addEventListener('click',()=>send({action:'cancel',order_id:document.getElementById('order').value}));
</script>
</body>
</html>`)
}

func catalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"products": productList})
}

func createSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, err := randomToken()
	if err != nil {
		http.Error(w, "session creation failed", http.StatusInternalServerError)
		return
	}
	accounts.Lock()
	accounts.values[token] = &account{
		balance:    startingBalance,
		orders:     make(map[string]*reservation),
		requestIDs: make(map[string]struct{}),
	}
	accounts.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, sessionResponse{Token: token, Balance: startingBalance, Products: productList})
}

func socket(w http.ResponseWriter, r *http.Request) {
	account := lookupAccount(r.URL.Query().Get("token"))
	if account == nil {
		http.Error(w, "unknown session", http.StatusUnauthorized)
		return
	}
	connection, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer connection.Close()
	connection.SetReadLimit(4096)

	for {
		var message clientMessage
		if err := connection.ReadJSON(&message); err != nil {
			return
		}
		response := process(account, message)
		if err := connection.WriteJSON(response); err != nil {
			return
		}
	}
}

func process(account *account, message clientMessage) serverMessage {
	switch message.Action {
	case "snapshot":
		return account.snapshot()
	case "order":
		return account.placeOrder(message)
	case "cancel":
		return account.cancel(message)
	default:
		return serverMessage{Status: "error", Message: "unknown action", Balance: account.currentBalance()}
	}
}

func (account *account) placeOrder(message clientMessage) serverMessage {
	item, ok := products[message.ProductID]
	if !ok || message.Quantity != 1 {
		return serverMessage{Status: "error", Message: "unknown product or quantity", Balance: account.currentBalance()}
	}
	if message.RequestID == "" {
		return serverMessage{Status: "error", Message: "request_id is required", Balance: account.currentBalance()}
	}
	observedBalance, rejection := account.beginOrder(message.RequestID, item.Price)
	if rejection != nil {
		return *rejection
	}

	confirmAvailability(item)

	order := &reservation{
		ID:         fmt.Sprintf("R-%06d", orderSequence.Add(1)),
		ProductID:  item.ID,
		Product:    item.Name,
		Price:      item.Price,
		Refundable: item.Refundable,
		Status:     "reserved",
	}
	account.commitOrder(order, observedBalance-item.Price)
	view := viewOf(order)
	response := serverMessage{Status: "reserved", Balance: account.currentBalance(), Order: &view}
	if item.ReturnsProof {
		response.Proof = flag
	}
	return response
}

func confirmAvailability(item product) {
	// The allocator is an upstream system. Its round trip leaves the earlier balance snapshot stale.
	time.Sleep(250 * time.Millisecond)
}

func (account *account) commitOrder(order *reservation, chargedBalance int) {
	account.mu.Lock()
	defer account.mu.Unlock()
	account.pending--
	account.orders[order.ID] = order
	account.balance = chargedBalance
}

func (account *account) beginOrder(requestID string, price int) (int, *serverMessage) {
	account.mu.Lock()
	defer account.mu.Unlock()
	if _, exists := account.requestIDs[requestID]; exists {
		response := serverMessage{Status: "duplicate", Message: "request_id already processed", Balance: account.balance}
		return 0, &response
	}
	account.requestIDs[requestID] = struct{}{}
	if len(account.orders)+account.pending >= maxReservations {
		response := serverMessage{Status: "error", Message: "reservation limit reached", Balance: account.balance}
		return 0, &response
	}
	if account.balance < price {
		response := serverMessage{Status: "declined", Message: "insufficient credits", Balance: account.balance}
		return 0, &response
	}
	account.pending++
	return account.balance, nil
}

func (account *account) cancel(message clientMessage) serverMessage {
	if message.OrderID == "" || message.RequestID == "" {
		return serverMessage{Status: "error", Message: "order_id and request_id are required", Balance: account.currentBalance()}
	}
	if !account.claimRequestID(message.RequestID) {
		return serverMessage{Status: "duplicate", Message: "request_id already processed", Balance: account.currentBalance()}
	}

	account.mu.Lock()
	defer account.mu.Unlock()
	order, ok := account.orders[message.OrderID]
	if !ok {
		return serverMessage{Status: "error", Message: "reservation not found", Balance: account.balance}
	}
	if order.Status != "reserved" {
		return serverMessage{Status: "error", Message: "reservation is already closed", Balance: account.balance}
	}
	if !order.Refundable {
		return serverMessage{Status: "error", Message: "reservation is not refundable", Balance: account.balance}
	}
	order.Status = "canceled"
	account.balance += order.Price
	view := viewOf(order)
	return serverMessage{Status: "canceled", Balance: account.balance, Order: &view}
}

func (account *account) claimRequestID(requestID string) bool {
	account.mu.Lock()
	defer account.mu.Unlock()
	if _, exists := account.requestIDs[requestID]; exists {
		return false
	}
	account.requestIDs[requestID] = struct{}{}
	return true
}

func (account *account) currentBalance() int {
	account.mu.Lock()
	defer account.mu.Unlock()
	return account.balance
}

func (account *account) snapshot() serverMessage {
	account.mu.Lock()
	defer account.mu.Unlock()
	orders := make([]reservationView, 0, len(account.orders))
	for _, order := range account.orders {
		orders = append(orders, viewOf(order))
	}
	sort.Slice(orders, func(i, j int) bool { return orders[i].ID < orders[j].ID })
	return serverMessage{Status: "snapshot", Balance: account.balance, Orders: orders, Products: productList}
}

func viewOf(order *reservation) reservationView {
	return reservationView{
		ID:         order.ID,
		ProductID:  order.ProductID,
		Product:    order.Product,
		Price:      order.Price,
		Refundable: order.Refundable,
		Status:     order.Status,
	}
}

func lookupAccount(token string) *account {
	accounts.RLock()
	defer accounts.RUnlock()
	return accounts.values[token]
}

func randomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
