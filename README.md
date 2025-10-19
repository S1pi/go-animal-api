# Animal API - Palvelinohjelmointitehtävä

REST API eläintietojen hallintaan. Toteutettu Go:lla ja MongoDB:llä.

## Suoritetut stepit

### Step 1: Tutoriaalien opiskelu

Tutustuttu Go REST API tutoriaaleihin ja opeteltu seuraavat asiat:

- Go:n perusrakenteet ja syntaksi
- REST API:n toteutus Go:lla ja Gorilla Mux -reitittimellä
- MongoDB:n integrointi Go-sovellukseen
- HTTP-pyyntöjen käsittely (GET, POST, PUT, DELETE)
- JSON-datan käsittely Go:ssa (encoding/decoding)
- CRUD-operaatioiden toteutus
- Error handling ja HTTP-statuskoodien käyttö
- Projektirakenteen organisointi (controllers, models, router)

### Step 2: API:n toteutus

Toteutettu täydellinen REST API seuraavilla ominaisuuksilla:

- **GET** - Kaikkien eläinten haku (`/animals`) ja yksittäisen eläimen haku (`/animals/{id}`)
- **POST** - Uuden eläimen luonti validoinnilla (pakolliset kentät: name, species)
- **PUT** - Olemassa olevan eläimen päivitys
- **DELETE** - Eläimen poisto
- **MongoDB** - Tietojen pysyvä tallennus MongoDB-tietokantaan
- **Validointi** - Syötteiden tarkistus (tyhjät arvot estetty)
- **Error handling** - Asianmukaiset HTTP-statuskoodit (200, 201, 204, 400, 404, 500)

## Teknologiat

- **Go** (Gorilla Mux -reititin)
- **MongoDB** (tietokanta)
- **Docker** (MongoDB:n ajamiseen)

## Ohjelman käynnistys

1. Käynnistä MongoDB Docker-kontissa:

   ```bash
   docker-compose up -d
   ```

2. Käynnistä sovellus:
   ```bash
   go run main.go
   ```

API on käytettävissä osoitteessa `http://localhost:8080`

## Toteutetut API-endpointit

### GET /animals

Hakee kaikki eläimet.

**Postman:**

- Method: `GET`
- URL: `http://localhost:8080/animals`

### GET /animals/{id}

Hakee yksittäisen eläimen ID:n perusteella.

**Postman:**

- Method: `GET`
- URL: `http://localhost:8080/animals/507f1f77bcf86cd799439011`

### POST /animals

Luo uuden eläimen. Vaatii `name` ja `species` kentät.

**Postman:**

- Method: `POST`
- URL: `http://localhost:8080/animals`
- Headers: `Content-Type: application/json`
- Body (raw JSON):

```json
{
  "name": "Leo",
  "species": "Leijona",
  "age": 5
}
```

### PUT /animals/{id}

Päivittää olemassa olevan eläimen tiedot.

**Postman:**

- Method: `PUT`
- URL: `http://localhost:8080/animals/507f1f77bcf86cd799439011`
- Headers: `Content-Type: application/json`
- Body (raw JSON):

```json
{
  "name": "Leo",
  "species": "Afrikkaninen leijona",
  "age": 6
}
```

### DELETE /animals/{id}

Poistaa eläimen ID:n perusteella.

**Postman:**

- Method: `DELETE`
- URL: `http://localhost:8080/animals/507f1f77bcf86cd799439011`
