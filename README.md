Fluxy Link Shortener

#### Sistema simples para encurtar URL's.
---
#### Objetivo: **minificar** links e transformá-los em textos pequenos



#### Rotas principais:
*   `/<image-id>`: Rota base para buscar as URL's. <br/>
Exemplo: *`http://localhost:8080/KDFEUQNJKK`*<br/>


*   `/post?url=your-url`: Rota para encurtar uma URL.
Exemplo de uso em python:
```python
import requests

url = "http://localhost:8080/post?url=https://google.com"

res = requests.post(url)
print(res.text)
```

 Exemplo de resposta:
 ```json
 {
       "ok": "Your URL: localhost:8080/KGFNLKBQFN"
 }
 ```

 é basicamente isso.
 espero que gostem, apesar de estar bem simples  **:3**

 ```
 }
 ```
```
```
