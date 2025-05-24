
const CONTENT_URL = "https://api.farhamahmad.com/personal-website/api/v1/content";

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