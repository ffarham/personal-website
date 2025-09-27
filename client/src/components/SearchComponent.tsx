import React, { useMemo } from "react";
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';
import { getSearchResults } from "../services/SearchService";
import MyContentCompound from "../ui/MyContentCompound";
import { ContentCompound } from "../types/content";

interface SearchComponentProps {
    searchQuery: string;
    setSearchQuery: React.Dispatch<React.SetStateAction<string>>;
    searchedDocuments: ContentCompound[];
    setSearchedDocuments: React.Dispatch<React.SetStateAction<ContentCompound[]>>;
    generatedSummary: string;
    setGeneratedSummary: React.Dispatch<React.SetStateAction<string>>;
    isDocumentLoading: boolean;
    setIsDocumentLoading: React.Dispatch<React.SetStateAction<boolean>>;
    isGenerationLoading: boolean;
    setIsGenerationLoading: React.Dispatch<React.SetStateAction<boolean>>;
    hasSearched: boolean;
    setHasSearched: React.Dispatch<React.SetStateAction<boolean>>;
    hasGeneratedSummary: boolean;
    setHasGeneratedSummary: React.Dispatch<React.SetStateAction<boolean>>;
    hasSearchedDocuments: boolean;
    setHasSearchedDocuments: React.Dispatch<React.SetStateAction<boolean>>;
    errorMessage: string;
    setErrorMessage: React.Dispatch<React.SetStateAction<string>>;
}

function SearchComponent( props: SearchComponentProps ) {
    const {
        searchQuery, setSearchQuery,
        searchedDocuments, setSearchedDocuments,
        generatedSummary, setGeneratedSummary,
        isDocumentLoading, setIsDocumentLoading,
        isGenerationLoading, setIsGenerationLoading,
        hasSearched, setHasSearched,
        hasGeneratedSummary, setHasGeneratedSummary,
        hasSearchedDocuments, setHasSearchedDocuments,
        errorMessage, setErrorMessage,
    } = props;
    
    const minQueryLength = 2
    const maxQueryLength = 100;
    const textAreaPlaceholder = "E.g., Where has Farham used Python?";
    const invalidSearchQueryErrMsg = "Please enter at least two characters.";
    const failedSearchErrorMessage = "Oops! Something went wrong!";
    
    const isLoading = useMemo(() => {
        return isDocumentLoading || isGenerationLoading;
    }, [isDocumentLoading, isGenerationLoading]);
    
    const handleSubmit = async () => {
        if (isLoading) return;
        const trimmedQuery = searchQuery.trim();
        setSearchQuery(trimmedQuery);

        if (trimmedQuery.length < minQueryLength) {
            setErrorMessage(invalidSearchQueryErrMsg);
            return;
        }
        
        try {
            setHasSearched(false);
            setGeneratedSummary("");
            setIsDocumentLoading(true);
            setIsGenerationLoading(true);
            await getSearchResults(
                trimmedQuery,
                (documents: ContentCompound[]) => {
                    setSearchedDocuments(documents);
                    setIsDocumentLoading(false);
                    setHasSearchedDocuments(true);
                },
                (summaryContent: string) => {
                    setGeneratedSummary((curr) => curr + summaryContent);
                    setIsGenerationLoading(false);
                    setHasGeneratedSummary(true);
                }
            );
        } catch (error) {
            if (isLoading) {
                setErrorMessage(failedSearchErrorMessage)
            }
            setIsDocumentLoading(false);
            setIsGenerationLoading(false);
        }
    };

    const handleQueryChange = (e) => {
        setSearchQuery(e.target.value);
        setErrorMessage("")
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
        setGeneratedSummary("");
        setErrorMessage("");
        setHasGeneratedSummary(false);
        setHasSearchedDocuments(false);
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
                <div
                    className={"flex flex-row-reverse justify-between" + (isLoading ? " pointer-events-none": "")}
                >
                    <p className="text-xs md:text-sm">Characters remaining: {maxQueryLength - searchQuery.length}</p>
                    <a hidden={searchQuery === '' && (searchedDocuments.length === 0)} className="text-xs md:text-sm cursor-pointer" onClick={onClearClick}>Clear</a>
                </div>
            </div>
            {
                isDocumentLoading && isGenerationLoading
                ? <div className="flex flex-col gap-y-8 justify-center items-center pt-12">
                    <div className="animate-spin rounded-full h-8 w-8 md:h-12 md:w-12 border-b-2 border-blue-500" />
                     <div className="flex flex-col gap-y-2 items-center">
                        <span className="text-sm md:text-base">Tokenising Farham's life...</span>
                    </div>
                </div>
                : errorMessage.length > 0 || (hasSearched && searchedDocuments.length === 0 && generatedSummary.length === 0)
                    ? <div className="flex flex-row gap-2 items-center">
                        <FontAwesomeIcon icon={faTriangleExclamation} className="text-red-500"/>
                        <span className="text-sm md:text-base !text-red-500">
                            {errorMessage}
                        </span>
                    </div>
                    : <div>
                        {
                            isGenerationLoading
                            ? <div className="flex flex-row gap-x-4 items-center pt-6">
                                <div className="animate-spin rounded-full h-4 w-4 md:h-6 md:w-6 border-b-2 border-blue-500" />
                                <span className="text-sm md:text-base">Generating a summary</span>
                            </div>
                            : generatedSummary.length == 0
                                ? hasGeneratedSummary
                                    ? <div className="flex flex-row gap-2 items-center">
                                        <FontAwesomeIcon icon={faTriangleExclamation} className="text-red-500"/>
                                        <span className="text-sm md:text-base !text-red-500">
                                            Unable to generate a summary for your query.
                                        </span>
                                    </div>
                                    : <></>
                                : <div className="flex flex-col gap-y-2 md:gap-y-4 mt-8 ">
                                    <span className="text-sm md:text-base font-semibold">
                                        Summary
                                    </span>
                                     <p className="text-xs md:text-sm">
                                        {generatedSummary}
                                    </p>
                                </div>
                        }
                        {
                            hasSearched || hasGeneratedSummary || hasSearchedDocuments
                            ? <hr className="m-4"/>
                            : <></>
                        }
                        {
                            isDocumentLoading
                            ? <div className="flex flex-col gap-y-8 justify-center items-center pt-12">
                                <div className="animate-spin rounded-full h-8 w-8 md:h-12 md:w-12 border-b-2 border-blue-500" />
                                <div className="flex flex-col gap-y-2 items-center">
                                    <span className="text-sm md:text-base">Getting relevant documents...</span>
                                </div>
                            </div>
                            : searchedDocuments.length === 0
                                ? hasSearchedDocuments
                                    ? <div className="flex flex-row gap-2 items-center">
                                        <FontAwesomeIcon icon={faTriangleExclamation} className="text-red-500"/>
                                        <span className="text-sm md:text-base !text-red-500">
                                            No documents found for your query.
                                        </span>
                                    </div>
                                    : <></>
                                : <div className="flex flex-col gap-y-8 mt-8">
                                    <ol className="relative border-s border-gray-500">
                                        {searchedDocuments.map((compound, index) => {
                                            return <MyContentCompound key={index} {...{index, maxCompounds: searchedDocuments.length, compound}} />
                                        })}
                                    </ol>
                                </div>  
                        }
                    </div>
            }
        </div>
    </>
    );
}

export default SearchComponent;