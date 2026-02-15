
# Frontend and backend for llama.cpp server

## Frontend

![front](image.png)


Built using HTML, CSS, JavaScript, and Tailwind CSS for local language model inference.

## Installation

To use this project, you need to have a local language model running on a llama.cpp server accessible at `http://localhost:8088`. 

## Usage

1. **Open the HTML file**:
   - You can open the HTML file directly in a web browser or host it on a local server.

2. **Type your prompt**:
   - Enter your text prompt in the text area.

3. **Generate AI Response**:
   - Click the "Generate" button to send your prompt to the local language model and receive an AI-generated response.

## Features

- **Markdown Rendering**: The AI responses are rendered in Markdown format for better readability.
- **Copy Code Snippets**: Click the "Copy" button next to code blocks to easily copy the code.
- **Loading Indicator**: A loading spinner is displayed while the AI is processing your request.
- **Responsive Design**: The interface is designed to be responsive and works well on both desktop and mobile devices.


## Backend. Chat Proxy Server

A simple Go-based proxy server for forwarding chat requests to an OpenAI-like API endpoint.

It used as backend for llama.cpp server. It's seems it can be modified to work with cloud providers (add API key using).

The server will start running on `http://localhost:8087`.

## Configuration

The server reads its configuration (llama.cpp server) from a JSON file named `config.json`. Here is an example of what the configuration file should look like:

```json
{
    "base_url": "http://localhost:8088/v1",
    "model_name": "qwen2.5-coder-7b",
    "max_history": 10,
    "system_prompt": "You are a helpful coding assistant. Use Markdown."
}
```

## License

This project is licensed under the [MIT License](LICENSE).

Feel free to add more sections as needed.
