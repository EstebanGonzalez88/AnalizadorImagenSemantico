function sendQuery(){

    let q = document.getElementById("query").value

    fetch("/query",{
        method:"POST",
        body:q
    })
    .then(r=>r.json())
    .then(data=>{

        console.log("RESPUESTA:", data) 

        let result = document.getElementById("result")
        let gallery = document.getElementById("gallery")

        gallery.innerHTML = ""

        if(data.error){
            result.innerHTML = "❌ " + data.error
            return
        }

        if(!data.results || data.results.length === 0){
            result.innerHTML = "⚠️ No hay resultados en la BD"
            return
        }

        result.innerHTML = "✅ Consulta válida"

        data.results.forEach(r=>{

            console.log("ITEM:", r) // 🔥 DEBUG

            let div = document.createElement("div")
            div.className = "card"

            let imgPath = r.imagen.replace("../", "/")

            div.innerHTML = `
                <img src="${imgPath}" width="120">
                <p>Edad: ${r.edad}</p>
                <p>Emoción: ${r.emocion}</p>
            `

            gallery.appendChild(div)
        })
    })
}

function upload(){
    const input = document.getElementById("image")
    if(!input.files || input.files.length === 0){
        alert("Selecciona una imagen antes de subir")
        return
    }

    const formData = new FormData()
    formData.append("image", input.files[0])

    fetch("/upload", {
        method: "POST",
        body: formData
    })
    .then(r => r.text())
    .then(txt => {
        console.log("Upload response:", txt)
        alert(txt)
    })
    .catch(err => {
        console.error("Upload error:", err)
        alert("Error al subir imagen: " + err.message)
    })
}
