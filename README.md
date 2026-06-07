# ASCII Art Web Generator

A full-stack Go web application that provides a graphical user interface (for web browsers) to generate ASCII art. This program receives text data and banner selection requests directly from a web page, processes them on the backend, and renders the stylized text layout back to the user.

## Usage

Follow these steps to run and access the web application locally:

1. Navigate to the project root directory in your terminal.
2. Start the network listening port by running:
   ```bash
   go run .

```

3. Open your web browser and manually type the following address:
```text
http://localhost:8080

```


4. Fill out the text area, select your desired banner font, and click **Generate ASCII Art**.

## Implementation Details

### How Data Moves Through the Network

When the server engine starts, it opens a port and listens 24/7 for network packets. The routing works through a system of specialized "doors" (handlers):

1. **The First Door (`homeHandler`)**: When a user visits the webpage for the first time, this function answers the door. It makes sure the request path is strictly the root (`/`), loads the `templates/index.html` file into memory, and sends a blank page template over to the browser.
2. **The Second Door (`asciiHandler`)**: When the user types text into the text area and selects a banner, the browser packages that data into an encoded format: `"text=your-input&banner=chosen-banner"`. This string is shipped through the network inside a packet called the **HTTP Request Body** using the secure `POST` method. The `asciiHandler` intercepts this payload, extracts the inputs, and triggers the ASCII generation matrix.

### ASCII Generation Algorithm

1. **File Retrieval**: The backend takes the banner name and maps it directly to its location inside the isolated `banners/` folder (e.g., `banners/standard.txt`).
2. **File Processing**: The application reads the text file data using an `os.ReadFile` configuration and splits the banner font content by newline characters (`\n`) into an array of individual rows.
3. **Matrix Mapping**: The program cleans manual literal newline escapes (`\n`) from the user's input, steps through the fixed visual row height of the font (8 rows), calculates the exact byte offset of each character, and dynamically builds the finished art using a memory-efficient `strings.Builder` buffer.
4. **Template Update**: The completed ASCII text string replaces the empty `{{.}}` field in the HTML, and the full page is flushed back across the network to display the results directly on the home page.

## HTTP Status Codes

To ensure predictable behavior across the client-server relationship, the endpoints map their network conditions to explicit HTTP Status Codes:

* **`200 OK`**: Returned if the data packet transfers cleanly and the ASCII art generation succeeds without errors.
* **`404 Not Found`**: Triggered immediately if someone knocks on an unrecognized path outside of our explicit handler routes.
* **`405 Method Not Allowed`**: Dispatched if a user tries to bypass the web form interface by hitting the `/ascii-art` pipeline with a `GET` request instead of a structured `POST` packet.
* **`500 Internal Server Error`**: Serves as a global safety net for unhandled system exceptions, such as missing banner files or a failure inside the HTML template parser.


## Authors
Daniel Sunday - [@dasunday]
Onyeka Nwanna - [@onwanna]
Divine Raphael - [@draphael]