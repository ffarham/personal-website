
const BASE_URL = "https://api.farhamahmad.com/embedding-service"
const TEXT_EMBEDDING_URL = BASE_URL + "/api/v1/text"

export const getTextEmbedding = async (query) => {
    try {
        const url = TEXT_EMBEDDING_URL + `?query=${encodeURIComponent(query)}`
        const response = await fetch(url, {
            method: "GET",
        });

        if (!response.ok) {
            const errorData = await response.json().catch(() => ({ message: `Server responded with ${response.status}` }));
            throw new Error(errorData.message || `HTTP error! status: ${response.status}`);
        }
        return response.json();
    } catch (error) {
        console.error("error: ", error)
        throw error;
    }
}