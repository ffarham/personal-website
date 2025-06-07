import { useMemo, useState } from "react";
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';
import { getSearchResults } from "../services/SearchService";
import MyContentCompound from "../ui/MyContentCompound";
import { ContentCompound } from "../types/content";

interface SearchComponentProps {
    searchQuery: string;
    setSearchQuery: (query: string) => void;
    searchedDocuments: ContentCompound[];
    setSearchedDocuments: (documents: ContentCompound[]) => void;
    hasSearched: boolean;
    setHasSearched: (hasSearched: boolean) => void;
    searchErrorMessage: string;
    setSearchErrorMessage: (errorMessage: string) => void;

}

function SearchComponent( props: SearchComponentProps ) {
    const {
        searchQuery, setSearchQuery,
        searchedDocuments, setSearchedDocuments,
        hasSearched, setHasSearched,
        searchErrorMessage, setSearchErrorMessage,    
    } = props;
    
    const minQueryLength = 3
    const maxQueryLength = 100;
    const textAreaPlaceholder = "E.g., Where has Farham used Python?";
    const invalidSearchQueryErrMsg = "Please enter at least three characters.";
    const failedSearchErrorMessage = "Oops! Something went wrong!";
    
    const [isSearchLoading, setIsSearchLoading] = useState(false);
    const isLoading = useMemo(() => {
        return isSearchLoading;
    }, [isSearchLoading]);
    
    const handleSubmit = async () => {
        if (isLoading) return;
        const trimmedQuery = searchQuery.trim();
        setSearchQuery(trimmedQuery);

        if (trimmedQuery.length < minQueryLength) {
            setSearchErrorMessage(invalidSearchQueryErrMsg);
            return;
        }
        
        try {
            setIsSearchLoading(true);
            await getSearchResults(
                trimmedQuery,
                (documents: ContentCompound[]) => {
                    setSearchedDocuments(documents);
                }
            );
            setHasSearched(true);
        } catch (error) {
            setSearchErrorMessage(failedSearchErrorMessage)
        }
        setIsSearchLoading(false);
    };

    const handleQueryChange = (e) => {
        setSearchQuery(e.target.value);
        setSearchErrorMessage("")
    };

    const handleOnKeyDown = (e) => {
        if (e.key === "Enter") {
            e.preventDefault();
            handleSubmit();
        }
    };

    const onClearClick = () => {
        setSearchQuery("");
        setSearchedDocuments([]);
        setSearchErrorMessage("");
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
                    maxLength={maxQueryLength}
                    value={searchQuery}
                    placeholder={textAreaPlaceholder}
                    onChange={handleQueryChange}
                    onKeyDown={handleOnKeyDown}
                    className="text-xs md:text-sm px-2 py-2 border md:border-2 rounded-2xl placeholder-gray-500 resize-none overflow-hidden field-sizing-content min-h-12"
                />
                <div className="flex flex-row-reverse justify-between">
                    <p className="text-xs md:text-sm">Characters remaining: {maxQueryLength - searchQuery.length}</p>
                    <a hidden={searchQuery === '' && searchedDocuments.length === 0} className="text-xs md:text-sm cursor-pointer" onClick={onClearClick}>Clear</a>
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
                : searchErrorMessage.length > 0
                    ? <div className="flex flex-row gap-2 items-center">
                        <FontAwesomeIcon icon={faTriangleExclamation} className="text-red-500"/>
                        <span className="text-sm md:text-base !text-red-500">
                            {searchErrorMessage}
                        </span>
                    </div>
                    : !hasSearched 
                        ? <></>
                        : searchedDocuments.length === 0
                            ? <div className="text-sm md:text-base mt-8">
                                No results found for your query.
                            </div>
                            : <div className="flex flex-col gap-y-8 mt-8">
                                <div hidden={true}> this is the summary section</div>
                                <ol className="relative border-s border-gray-500">
                                    {searchedDocuments.map((compound, index) => {
                                        return <MyContentCompound key={index} {...{index, maxCompounds: searchedDocuments.length, compound}} />
                                    })}
                                </ol>
                            </div> 
            }
        </div>
    </>
    );
}

export default SearchComponent;