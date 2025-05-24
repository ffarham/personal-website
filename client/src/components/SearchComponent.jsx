import { useState } from "react";
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faHourglass1,faHourglass2, faHourglass3, faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';

function SearchComponent() {
    
    const maxSearchLength = 100;
    const textAreaPlaceholder = "E.g., Where has Farham used Python?";

    const [searchContent, setSearchContent] = useState("");
    const [searchable, setSearchable] = useState(true);
    const [displayError, setDisplayError] = useState(false);
    const [hourglassIcon, setHourglassIcon] = useState(faHourglass1);

    const handleSubmit = async () => {
        if (!searchable) return;

        setSearchable(false);
        
        setTimeout(() => {
            setHourglassIcon(faHourglass2);
        }, 750);

        setTimeout(() => {
            setHourglassIcon(faHourglass3);
        }, 1500);

        setTimeout(() => {
            setSearchable(true);
            setHourglassIcon(faHourglass1);
        }, 2000);
    };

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
        setDisplayError(false);
    }

    return (
    <>
        <div className="flex flex-col gap-y-2">
            <div className="flex flex-row gap-x-2 items-center">
                <span className="text-base md:text-lg">Search</span>
                <div hidden={searchable}>
                    <FontAwesomeIcon icon={hourglassIcon} className="text-orange-300"/>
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
                    className="text-xs md:text-sm px-2 py-2 border md:border-2 rounded-2xl placeholder-gray-500 resize-none overflow-hidden field-sizing-content min-h-12"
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