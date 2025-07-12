
const CONTENT_URL = import.meta.env.VITE_CONTENT_API_URL;

export const getContent = async () => {
    try {
        const response = await fetch(CONTENT_URL, {
            method: "GET",
        });
        if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);

        return response.json();
    } catch (error) {
        throw error;
    }
};