
const BASE_URL = "https://api.farhamahmad.com/embedding-service"
const TEXT_EMBEDDING_URL = BASE_URL + "/api/v1/text"

export const getTextEmbedding = async (query): Promise<number[]> => {
    if (query === "") {
        return [];
    }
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
};

export const areEmbeddingsSimilar = (emb1, emb2) => {
    const similarity = cosineSimilarity(emb1, emb2);
    // console.log("similarity: ", similarity);
    return similarity >= 0.6;
};

function cosineSimilarity(emb1, emb2) {

    if (emb1.length !== emb2.length) {
        throw new Error("embeddings have different length " + emb1.length + " " + emb2.length);
    }
    
    let dotProduct = 0;
    let magnitude1 = 0;
    let magnitude2 = 0;
    
    for (let i = 0; i < emb1.length; i++) {
      dotProduct += emb1[i] * emb2[i];
      magnitude1 += emb1[i] * emb1[i];
      magnitude2 += emb2[i] * emb2[i];
    }
    magnitude1 = Math.sqrt(magnitude1);
    magnitude2 = Math.sqrt(magnitude2);
    
    if (magnitude1 === 0 || magnitude2 === 0) {
      return 0;
    }
    
    return dotProduct / (magnitude1 * magnitude2);
  }