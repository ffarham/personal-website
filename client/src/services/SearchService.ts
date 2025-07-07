import { ContentCompound } from "../types/content";

const SEARCH_URL = "https://api.farhamahmad.com/personal-website/api/v1/search";
const searchDocumentsEvent = "documents";
const searchSummaryEvent = "summary";
const completeEvent = "complete";

export const getSearchResults = async (
    query: string,
    onDocuments: (compounds: ContentCompound[]) => void,
    onSummary: (content: string) => void,
): Promise<void> => {

    return new Promise((resolve, reject) => {
        const url = SEARCH_URL + "?query=" + encodeURIComponent(query);
        const eventSource = new EventSource(url);
        
        eventSource.addEventListener(searchDocumentsEvent, (e) => {
            try {
                const compounds: ContentCompound[] = JSON.parse(e.data);
                onDocuments(compounds);
            } catch (ex) {
                reject(new Error("failed to parse search documents, ", ex))
            }
        });

         eventSource.addEventListener(searchSummaryEvent, (e) => {
            try {
                const content: string = e.data;
                onSummary(content);
            } catch (ex) {
                reject(new Error("failed to generate a summary, ", ex))
            }
        });
         
        // complete event
        eventSource.addEventListener(completeEvent, () => {
            resolve();
            eventSource.close();
        });

        // error events
        eventSource.onerror = (err) => {
            reject(new Error("failed to get search results"));
            eventSource.close(); 
        };
    });
};

