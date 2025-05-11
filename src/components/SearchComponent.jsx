import { useState } from "react";
import { getTextEmbedding } from "../services/EmbeddingService";
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faStopwatch } from '@fortawesome/free-solid-svg-icons';

function SearchComponent({ onEmbUpdate }) {
    
    const maxSearchLength = 100;
    const textAreaPlaceholder = "E.g., Where has Farham used Python?";

    const [searchContent, setSearchContent] = useState("");
    const [searchable, setSearchable] = useState(true);

    const handleSubmit = async () => {
        if (!searchable) return;

        setSearchable(false);
        const embPromise = await getTextEmbedding(searchContent);
        onEmbUpdate(embPromise);
        setTimeout(() => {
            setSearchable(true);
        }, 2000);
    };

    const handleContentChange = (e) => {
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
            <div className="flex flex-row gap-x-2 items-center">
                <span className="text-sm md:text-base">Search</span>
                <div hidden={searchable}>
                    <FontAwesomeIcon icon={faStopwatch} className="text-yellow-400 animate-pulse "/>
                </div>
            </div>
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