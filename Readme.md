# Go REST API

Basit bir HTTP sunucusu örneği. Go'nun standart `net/http` kütüphanesiyle yazılmış, JSON döndüren iki endpointi olan minimal bir REST API'dir.

---

## Proje Yapısı

```
.
└── main.go   # Tüm uygulama tek dosyada
```

---

## Veri Modeli

```go
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}
```

`User` struct'ı, bir kullanıcıyı temsil eden veri modelidir.

| Alan   | Go Tipi | JSON Karşılığı | Açıklama         |
|--------|---------|----------------|------------------|
| `ID`   | `int`   | `"id"`         | Kullanıcı kimliği |
| `Name` | `string`| `"name"`       | Kullanıcı adı    |

**Struct tag'leri** (`json:"..."`) Go'nun hangi alanı JSON'da hangi isimle serialize edeceğini belirtir. Örneğin `ID` alanı, JSON çıktısında `"id"` olarak görünür; büyük harfle değil.

---

## Endpointler

### `GET /`

```go
func Home(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("API is running"))
}
```

Sunucunun ayakta olup olmadığını kontrol etmek için kullanılan basit bir **healthcheck** endpointidir.

- **İstek:** `GET http://localhost:8080/`
- **Yanıt:** `API is running` (düz metin)

---

### `GET /user`

```go
func GetUser(w http.ResponseWriter, r *http.Request) {
    user := User{
        ID:   1,
        Name: "Türker",
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}
```

Sabit bir kullanıcı nesnesi oluşturup JSON formatında döndürür.

- **İstek:** `GET http://localhost:8080/user`
- **Yanıt:**
```json
{
  "id": 1,
  "name": "Türker"
}
```

#### Ne oluyor satır satır?

1. `User{ID: 1, Name: "Türker"}` → Bellekte bir User nesnesi oluşturulur.
2. `w.Header().Set("Content-Type", "application/json")` → Tarayıcı/istemciye "bu yanıt JSON formatında" bilgisi verilir.
3. `json.NewEncoder(w).Encode(user)` → `user` struct'ı JSON'a dönüştürülüp doğrudan HTTP yanıtına yazılır.

---

## Sunucu Başlatma

```go
func main() {
    http.HandleFunc("/", Home)
    http.HandleFunc("/user", GetUser)
    http.ListenAndServe(":8080", nil)
}
```

| Satır | Açıklama |
|-------|----------|
| `http.HandleFunc("/", Home)` | `"/"` path'ine gelen istekleri `Home` fonksiyonuna yönlendirir |
| `http.HandleFunc("/user", GetUser)` | `"/user"` path'ine gelen istekleri `GetUser` fonksiyonuna yönlendirir |
| `http.ListenAndServe(":8080", nil)` | Sunucuyu **8080** portunda başlatır. `nil` → Go'nun varsayılan router'ı kullanılır |

---

## Çalıştırma

```bash
go run main.go
```

Sunucu başladıktan sonra aşağıdaki adreslerden test edebilirsin:

```bash
# Healthcheck
curl http://localhost:8080/

# Kullanıcı verisi
curl http://localhost:8080/user
```

---

## Öğrenilen Temel Kavramlar

- **`net/http`** — Go'nun standart HTTP kütüphanesi, harici paket gerektirmez.
- **Handler Fonksiyonu** — `(w http.ResponseWriter, r *http.Request)` imzasına sahip her fonksiyon bir HTTP handler olabilir.
- **`http.ResponseWriter`** — Yanıtı yazmak için kullanılan arayüz (`w`).
- **`*http.Request`** — Gelen isteğin bilgilerini (header, body, method vb.) taşır (`r`).
- **`encoding/json`** — Go struct'larını JSON'a (ve JSON'ı struct'a) çeviren standart kütüphane.
- **Struct Tag** — Struct alanlarına meta bilgi eklemek için kullanılan Go sözdizimi (`` `json:"..."` ``).

---

## Geliştirme Fikirleri

Bu projeyi genişletmek için yapabileceklerin:

- [ ] Birden fazla kullanıcı için slice/map tabanlı in-memory depo ekle
- [ ] `POST /user` endpointi ile yeni kullanıcı oluşturma
- [ ] URL parametresiyle (`/user?id=1`) belirli kullanıcı getirme
- [ ] Hata durumları için `http.Error()` kullanımı
- [ ] Harici router kütüphanesi entegrasyonu (örn. [`gorilla/mux`](https://github.com/gorilla/mux) veya [`chi`](https://github.com/go-chi/chi))