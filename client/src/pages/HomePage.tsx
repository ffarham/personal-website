import { useState, useEffect } from 'react';

import ProfileComponent from "../components/ProfileComponent";
import ExperienceComponent from '../components/ExperienceComponent';
import EducationComponent from '../components/EducationComponent';
import ProjectComponent from '../components/ProjectComponent';
import SearchComponent from '../components/SearchComponent';
import { getContent } from '../services/ContentService';
import { ContentCompound } from '../types/content';
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';

type Contents = {
    experience: ContentCompound[],
    project: ContentCompound[],
    education: ContentCompound[]
}

function HomePage() {

    const isSearchUnderMaintainance = false;

    const HOME_TAB = 'home';
    const PROJECTS_TAB = 'projects';
    const EDUCATION_TAB = 'education';

    const [isLoading, setIsLoading] = useState(true);
    const [contents, setContents] = useState({} as Contents);
    const [activeTab, setActiveTab] = useState('home');
    const [searchToggle, setSearchToggle] = useState(true);

    // search component states
    const [searchQuery, setSearchQuery] = useState("");
    const [searchedDocuments, setSearchedDocuments] = useState([] as ContentCompound[]);
    const [hasSearched, setHasSearched] = useState(false);
    const [errorMessage, setErrorMessage] = useState("");

    useEffect(() => {
        getContent()
            .then((data: Contents) => {
                setContents(data);
                setIsLoading(false);
            })
            .catch((error) => {
                // TODO: add error page/UI
                console.error("Error fetching content:", error);
            });
    }, []);

    return (
    <>
        <div className="grid grid-cols-12">
            <div className="col-start-1 col-end-13 md:col-end-5 lg:col-end-4 flex flex-col gap-y-4 items-center">
                <ProfileComponent />
            </div>
            <div className="col-start-1 md:col-start-6 lg:col-start-5 col-end-13 mt-8 md:mt-0 flex flex-col gap-y-8 md:gap-y-12">
                {
                    isLoading
                    ? <div className="flex flex-col gap-y-8 justify-center items-center h-full">
                        <div className="animate-spin rounded-full h-8 w-8 md:h-12 md:w-12 border-b-2 border-blue-500" />
                        <div className="flex flex-col gap-y-2 items-center">
                            <span className="text-sm md:text-base">Fetching content...</span>
                            <span className="text-xs md:text-sm">Whilst you wait, click those icons in my profile.</span>
                        </div>
                    </div>
                    : <>
                        {
                            searchToggle
                            ? <div className="flex flex-col gap-y-2">
                                <div className="flex flex-row-reverse">
                                    <span
                                        onClick={() => setSearchToggle(false)}
                                        className="text-sm md:text-base !text-blue-500 transition-colors duration-300 cursor-pointer hover:!text-blue-700"
                                    >
                                        View Timeline
                                    </span>
                                </div>
                                {
                                    !isSearchUnderMaintainance
                                    ? <div className="w-full max-w-196">
                                        <SearchComponent {...{
                                            searchQuery, setSearchQuery,
                                            searchedDocuments, setSearchedDocuments,
                                            hasSearched, setHasSearched,
                                            errorMessage, setErrorMessage
                                            }} />
                                    </div>
                                    : <div className="flex flex-col items-center w-full">
                                        <div className="w-full max-w-196 pointer-events-none opacity-50">
                                            <SearchComponent {...{
                                                searchQuery, setSearchQuery,
                                                searchedDocuments, setSearchedDocuments,
                                                hasSearched, setHasSearched,
                                                errorMessage, setErrorMessage
                                                }} />
                                        </div>
                                        <div className="flex flex-row gap-x-2 items-center w-full max-w-196 text-yellow-600">
                                            <FontAwesomeIcon icon={faTriangleExclamation} />
                                            <p className="text-xs md:text-sm !text-yellow-600">Search is being upgraded!</p>
                                        </div>
                                    </div>
                                }
                            </div>
                            : <div className="flex flex-col gap-y-2">
                                <div className="flex flex-row-reverse">
                                    <span
                                        onClick={() => setSearchToggle(true)}
                                        className="text-sm md:text-base !text-blue-500 transition-colors duration-300 cursor-pointer hover:!text-blue-700"
                                        >
                                        Try Search
                                    </span>
                                </div>
                                <div className="flex flex-row gap-x-4 md:gap-x-8 justify-center w-full mb-6 md:justify-start text-sm md:text-base font-medium">
                                    <span
                                        onClick={() => setActiveTab('home')}
                                        className={(activeTab === HOME_TAB ? 'border-b md:border-b-2 border-blue-500' : '') + " cursor-pointer"}
                                        >
                                        EXPERIENCE
                                    </span>
                                    <span
                                        onClick={() => setActiveTab(PROJECTS_TAB)}
                                        className={(activeTab === PROJECTS_TAB ? 'border-b md:border-b-2 border-blue-500' : '') + " cursor-pointer"}
                                        >
                                        PROJECTS
                                    </span>
                                    <span
                                    onClick={() => setActiveTab(EDUCATION_TAB)}
                                    className={(activeTab === EDUCATION_TAB ? 'border-b md:border-b-2 border-blue-500' : '') + " cursor-pointer"}
                                    >
                                        EDUCATION
                                    </span>
                                </div>
        
                                { activeTab === HOME_TAB && <ExperienceComponent content={contents.experience} /> }
                                { activeTab === PROJECTS_TAB && <ProjectComponent content={contents.project} /> }
                                { activeTab === EDUCATION_TAB && <EducationComponent content={contents.education} /> }
                            </div>
                        }
                    </>
                }
            </div>
        </div>
    </>
    );
}

export default HomePage;