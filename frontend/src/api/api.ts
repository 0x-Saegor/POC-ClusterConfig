export async function postToAPI(endpoint: string, data: unknown): Promise<Response> {
    const normalized = endpoint.startsWith('/') ? endpoint : `/${endpoint}`;
    const url = `http://localhost:8080${normalized}`;

    // Convert Map payloads to plain objects for proper JSON serialization
    const payload = data instanceof Map ? Object.fromEntries(Array.from(data.entries())) : (data ?? {});

    return fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
    });
}