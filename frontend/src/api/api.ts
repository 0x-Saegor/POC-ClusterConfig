export async function postToAPI(data: unknown): Promise<Response> {
    const url = `http://${document.location.hostname}:8080/changeConfig`;

    const payload = data instanceof Map ? Object.fromEntries(Array.from(data.entries())) : (data ?? {});

    return fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
    });
}

export async function checkAPI(): Promise<boolean> {
    try {
        const url = `http://${document.location.hostname}:8080/online`;
    
        const response = await fetch(url, {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json',
            },
        });
        return response.ok;
    } catch (e) {
        return false;
    }
}