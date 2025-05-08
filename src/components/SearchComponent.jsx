import { useState } from "react";
import { getTextEmbedding } from "../services/EmbeddingService";

function SearchComponent() {
    
    const maxSearchLength = 100;
    const textAreaPlaceholder = "E.g., Where has Farham used Python?";

    const [searchContent, setSearchContent] = useState("");

    // TODO: make call to backend to get the embedding and return the promise
    const handleSubmit = async () => {
        console.log("submitting ", searchContent);
        const embPromise = await getTextEmbedding(searchContent);
        console.log("received data: ", embPromise)
    };

    const handleContentChange = (e) => {
        console.log("handling content change")
        setSearchContent(e.target.value);
    };

    const handleOnKeyDown = (e) => {
        if (e.key === "Enter") {
            e.preventDefault();
            handleSubmit();
        }
    };

    return (
    <>
        <div className="flex flex-col gap-y-2">
            <span className="text-sm md:text-base">Search</span>
            <div className="flex flex-col gap-y-1">
                <textarea
                    rows="2"
                    maxLength={maxSearchLength}
                    value={searchContent}
                    placeholder={textAreaPlaceholder}
                    onChange={handleContentChange}
                    onKeyDown={handleOnKeyDown}
                    className="text-xs md:text-sm px-2 py-1 border md:border-2 rounded-sm placeholder-gray-500 max-h-18"
                />
                <div className="flex flex-row-reverse">
                    <p className="text-xs md:text-sm">Characters remaining: {maxSearchLength - searchContent.length}</p>
                </div>
            </div>
        </div>
    </>
    );
}

export default SearchComponent;