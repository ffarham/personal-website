import { useState, useEffect } from 'react';

import ExperienceComponent from '../components/ExperienceComponent';
import EducationComponent from '../components/EducationComponent';
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { getContent } from '../services/ContentService';
import { ContentCompound } from '../types/content';
import { faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';

type Contents = {
    experience: ContentCompound[],
    education: ContentCompound[]
}

function TimelinePage() {

    const EXPERIENCE_TAB = 'experience';
    const EDUCATION_TAB = 'education';

    const [isContentLoading, setIsContentLoading] = useState(true);
    const [hasFetchContentFailed, setHasFetchContentFailed] = useState(false);
    const [contents, setContents] = useState({} as Contents);
    const [activeTab, setActiveTab] = useState(EXPERIENCE_TAB);

    useEffect(() => {
        getContent()
            .then((data: Contents) => {
                setContents(data);
                setIsContentLoading(false);
            })
            .catch(() => {
                setHasFetchContentFailed(true);
                setIsContentLoading(false);
            });
    }, []);

    return (
        <>
            <div className="grid grid-cols-12">
                <div className="col-start-1 col-end-13 md:col-start-2 md:col-end-12 lg:col-start-3 lg:col-end-11">
                    <div className="flex flex-row-reverse gap-x-4">
                        <a
                            href="/articles"
                            className="text-sm md:text-base !text-blue-500 transition-colors duration-300 cursor-pointer hover:!text-blue-700 p-2"
                        >
                            Articles
                        </a>
                        <a
                            href="/"
                            className="relative group cursor-pointer"
                        >
                            <div
                                className="absolute -inset-1 bg-gradient-to-r from-green-600 to-blue-600 rounded-lg blur opacity-25 group-hover:opacity-37 transition duration-1000 group-hover:duration-200">
                            </div>
                            <div
                                className="relative px-4 py-2 bg-white ring-1 ring-gray-900/5 rounded-lg leading-none flex items-top justify-start space-x-6 text-sm md:text-base !text-blue-500 "
                            >
                                <p className="text-sm md:text-base">Try Search</p>
                            </div>
                        </a>
                    </div>

                    <div className="mt-4">
                        <span className="text-2xl md:text-3xl">Timeline</span>
                    </div>

                     <div className="flex flex-col gap-y-2 mt-4">
                        <div
                            className="flex flex-row gap-x-4 md:gap-x-12 justify-center w-full mb-6 text-sm md:text-base font-medium"
                        >
                            <span
                                onClick={() => !isContentLoading && setActiveTab(EXPERIENCE_TAB)}
                                className={
                                    (activeTab === EXPERIENCE_TAB ? 'border-b md:border-b-2 border-blue-500' : '') 
                                    + (isContentLoading || hasFetchContentFailed ? '' : ' cursor-pointer')
                                }
                                >
                                EXPERIENCE
                            </span>
                            <span
                            onClick={() => !isContentLoading && setActiveTab(EDUCATION_TAB)}
                            className={
                                (activeTab === EDUCATION_TAB ? 'border-b md:border-b-2 border-blue-500' : '')
                                + (isContentLoading || hasFetchContentFailed ? '' : ' cursor-pointer')
                            }
                            >
                                EDUCATION
                            </span>
                        </div>

                        {
                            hasFetchContentFailed
                            ? <div className="flex flex-row gap-2 items-center">
                                <FontAwesomeIcon icon={faTriangleExclamation} className="text-red-500"/>
                                <span className="text-sm md:text-base !text-red-500">
                                    Oops! Something went wrong!
                                </span>
                            </div>
                            : isContentLoading
                                ? <div className="flex flex-col gap-y-8 justify-center items-center h-full">
                                    <div className="animate-spin rounded-full h-8 w-8 md:h-12 md:w-12 border-b-2 border-blue-500" />
                                    <div className="flex flex-col gap-y-2 items-center">
                                        <span className="text-sm md:text-base">Fetching content...</span>
                                        <span className="text-xs md:text-sm">Whilst you wait, click those icons in my profile.</span>
                                    </div>
                                </div> 
                                : <>
                                    { activeTab === EXPERIENCE_TAB && <ExperienceComponent content={contents.experience} /> }
                                    { activeTab === EDUCATION_TAB && <EducationComponent content={contents.education} /> }
                                </>
                        }
                    </div>
                </div>
            </div>

        </>
    );
}

export default TimelinePage;