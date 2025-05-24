import { useState } from "react";
// import { getTextEmbedding } from "../services/EmbeddingService";
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faHourglass3, faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';

function SearchComponent({ onEmbUpdate }) {
    
    const maxSearchLength = 100;
    const textAreaPlaceholder = "E.g., Where has Farham used Python?";

    const [searchContent, setSearchContent] = useState("");
    const [searchable, setSearchable] = useState(true);
    const [displayError, setDisplayError] = useState(false);

    // const handleSubmit = async () => {
    //     if (!searchable) return;

    //     setSearchable(false);
    //     try {
    //         const embPromise = await getTextEmbedding(searchContent);
    //         onEmbUpdate(embPromise);
    //     } catch {
    //         setDisplayError(true);
    //     }
    //     setTimeout(() => {
    //         setSearchable(true);
    //     }, 2000);

    // };

    const handleContentChange = (e) => {
        setSearchContent(e.target.value);
        setDisplayError(false);
    };

    const handleOnKeyDown = (e) => {
        if (e.key === "Enter") {
            e.preventDefault();
            handleSubmit();
        }
    };

    const onClearClick = () => {
        setSearchContent("");
        onEmbUpdate([]);
        setDisplayError(false);
    }

    return (
    <>
        <div className="flex flex-col gap-y-2">
            <div className="flex flex-row gap-x-2 items-center">
                <span className="text-sm md:text-base">Search</span>
                <div hidden={searchable}>
                    <FontAwesomeIcon icon={faHourglass3} className="text-orange-300 animate-pulse "/>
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
                <div className="flex flex-row-reverse justify-between">
                    <p className="text-xs md:text-sm">Characters remaining: {maxSearchLength - searchContent.length}</p>
                    <a hidden={searchContent === ''} className="text-xs md:text-sm cursor-pointer" onClick={onClearClick}>Clear</a>
                </div>
            </div>
            <div hidden={!displayError} className="flex flex-row gap-2 items-center">
                <FontAwesomeIcon icon={faTriangleExclamation} className="text-red-500"/>
                <span className="text-sm md:text-base !text-red-500">
                    Oops! Something went wrong!
                </span>
            </div>
        </div>
    </>
    );
}

export default SearchComponent;