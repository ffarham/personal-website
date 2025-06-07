import { useEffect, useMemo, useState } from "react";
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';
import { getSearchResults } from "../services/SearchService";
import MyContentCompound from "../ui/MyContentCompound";
import { ContentCompound } from "../types/content";

function SearchComponent() {
    
    const maxSearchLength = 100;
    const textAreaPlaceholder = "E.g., Where has Farham used Python?";

    const [searchContent, setSearchContent] = useState("");

    const [isSearchLoading, setIsSearchLoading] = useState(false);

    const [hasSearched, setHasSearched] = useState(false);
    const [documents, setDocuments] = useState([] as ContentCompound[]);
    
    const [errorMessage, setErrorMessage] = useState("");
    const [searchFailed, setSearchFailed] = useState(false);

    const isLoading = useMemo(() => {
        console.log("use memo: ", isSearchLoading);
        return isSearchLoading;
    }, [isSearchLoading]);
    
    const handleSubmit = async () => {
        if (isLoading) return;

        // TODO: validate the search content, returning and showcasing an error if invalid
        // trim + length (min 2) + utf8
        // semi colons dont work
        
        try {
            setIsSearchLoading(true);
            const searchResults = await getSearchResults(
                searchContent,
                (documents: ContentCompound[]) => {
                    setDocuments(documents);
                }
            );
            setHasSearched(true);
        } catch (error) {
            setSearchFailed(true);
        }
        setIsSearchLoading(false);
    };

    const handleContentChange = (e) => {
        setSearchContent(e.target.value);
        setSearchFailed(false);
        setHasSearched(false);
    };

    const handleOnKeyDown = (e) => {
        if (e.key === "Enter") {
            e.preventDefault();
            handleSubmit();
        }
    };

    const onClearClick = () => {
        setSearchContent("");
        setSearchFailed(false);
        setHasSearched(false);
    }

    return (
    <>
        <div className="flex flex-col gap-y-2">
            <div className="flex flex-row gap-x-2 items-center">
                <span className="text-base md:text-lg">Search</span>
            </div>
            <div className="flex flex-col gap-y-1">
                <textarea
                    rows={2}
                    disabled={isLoading}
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
            {
                isLoading
                ? <div className="flex flex-col gap-y-8 justify-center items-center pt-12">
                    <div className="animate-spin rounded-full h-8 w-8 md:h-12 md:w-12 border-b-2 border-blue-500" />
                     <div className="flex flex-col gap-y-2 items-center">
                        <span className="text-sm md:text-base">Tokenising Farham's life...</span>
                    </div>
                </div>
                : searchFailed
                    ? <div className="flex flex-row gap-2 items-center">
                        <FontAwesomeIcon icon={faTriangleExclamation} className="text-red-500"/>
                        <span className="text-sm md:text-base !text-red-500">
                            Oops! Something went wrong!
                        </span>
                    </div>
                    : !hasSearched 
                        ? <></>
                        : documents.length === 0
                            ? <div className="text-sm md:text-base mt-8">
                                No results found for your query.
                            </div>
                            : <div className="flex flex-col gap-y-8 mt-8">
                                <div hidden={true}> this is the summary section</div>
                                <ol className="relative border-s border-gray-500">
                                    {documents.map((compound, index) => {
                                        return <MyContentCompound key={index} {...{index, maxCompounds: documents.length, compound}} />
                                    })}
                                </ol>
                            </div> 
            }
        </div>
    </>
    );
}

export default SearchComponent;