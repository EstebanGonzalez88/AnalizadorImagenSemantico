import mysql.connector
import sys

img_path = sys.argv[1]
nombre = img_path.lower()

if "nino" in nombre:
    edad = 10
elif "joven" in nombre:
    edad = 25
elif "anciano" in nombre:
    edad = 65
else:
    edad = 30

if "feliz" in nombre:
    emocion = "happy"
elif "triste" in nombre:
    emocion = "sad"
elif "enojado" in nombre:
    emocion = "angry"
else:
    emocion = "neutral"

genero = "male"

db = mysql.connector.connect(
    host="localhost",
    user="root",
    password="1234",
    database="imagenes"
)

cursor = db.cursor()

sql = "INSERT INTO rostros (imagen, edad, genero, emocion) VALUES (%s,%s,%s,%s)"
val = (img_path, edad, genero, emocion)

cursor.execute(sql, val)
db.commit()

print("INSERT OK")