import { ContentCompound } from "../types/content";

const SEARCH_URL = "https://api.farhamahmad.com/personal-website/api/v1/search";
const searchDocumentsEvent = "documents"
const searchSummaryEvent = "summary"

export const getSearchResults = async (
    query: string,
    onDocuments: (compounds: ContentCompound[]) => void,
): Promise<void> => {

    return new Promise((resolve, reject) => {
        const url = SEARCH_URL + "?query=" + encodeURIComponent(query);
        const eventSource = new EventSource(url);
        
        eventSource.addEventListener(searchDocumentsEvent, (e) => {
            try {
                const compounds: ContentCompound[] = JSON.parse(e.data);
                onDocuments(compounds);
                resolve();
            } catch (ex) {
                reject(new Error("failed to parse search documents, ", ex))
            }
            // NOTE: remember to add this in catch block
            eventSource.close();
        });
        
        // error events
        eventSource.onerror = () => {
            reject(new Error("failed to get search results"));
            eventSource.close(); 
        };
    });
};

