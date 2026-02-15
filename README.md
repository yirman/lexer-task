# Rust-L Lexer (Go Implementation)

Este proyecto implementa un **Analizador Léxico (Lexer)** para el lenguaje "L", un subconjunto estricto del lenguaje de programación **Rust**.

El lexer ha sido generado utilizando el metacompilador **ANTLR v4** con el objetivo de compilación en **Go (Golang)**.

## 📋 Características del Lenguaje "L"
El lenguaje soporta los siguientes tokens básicos de Rust:
* **Keywords:** `fn`, `let`, `mut`, `if`, `else`, `while`, `return`
* **Tipos de Datos:** `i32`, `bool`
* **Operadores:** Asignación (`=`), Aritméticos (`+`, `-`, `*`, `/`), Comparación (`>`, `<`), Tipado (`:`, `->`).
* **Estructura:** Bloques delimitados por llaves `{ }` y paréntesis `( )`.
* **Comentarios:** De línea simple con `//`.


Enlace al archivo con gramática para ANTLR
[parser/RustL.g4](parser/RustL.g4)



## 🛠 Prerrequisitos

Para compilar y ejecutar este proyecto necesitas:

1.  **Java Runtime Environment (JRE) 1.8+**: Requerido únicamente para ejecutar la herramienta de generación de código ANTLR (el archivo `.jar`).
2.  **Go 1.18+**: Para compilar y ejecutar el lexer resultante.
3.  **ANTLR Tool**: Descarga `antlr-4.13.1-complete.jar` desde [antlr.org](https://www.antlr.org/download.html).

## 🚀 Instalación y Generación

Sigue estos pasos para configurar el entorno desde cero.

### 1. Inicializar el Módulo de Go
En la raíz del proyecto:<br><br>
go mod init rust-l-lexer


### 2. Generar el Código Fuente (El paso "Meta")
Ejecuta el comando de ANTLR para transformar la gramática .g4 en código Go.

java -jar /ruta/a/antlr-4.13.1-complete.jar -Dlanguage=Go -o parser parser/RustL.g4

Nota: Ajusta la ruta a tu archivo .jar de ANTLR.<br>
Este comando creará los archivos RustLLexer.go y RustLParser.go dentro de la carpeta parser/.


### 3. Instalar dependencias
go get [github.com/antlr4-go/antlr/v4](https://github.com/antlr4-go/antlr/v4)<br>
go mod tidy


### 4. Crea un archivo tests/input.l con código de ejemplo:
[tests/input.L](tests/input.L)


### 5. Ejecuta el Lexer
go run main.go tests/input.l


## Salida Esperada

Type: KW_FN           Text: "fn"<br>
Type: ID              Text: "main"<br>
Type: OP_LPAREN       Text: "("<br>
Type: OP_RPAREN       Text: ")"<br>
Type: OP_LBRACE       Text: "{"<br>
Type: KW_LET          Text: "let"<br>
Type: KW_MUT          Text: "mut"<br>
...