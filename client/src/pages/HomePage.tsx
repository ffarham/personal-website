import { useState, useEffect } from 'react';

import ProfileComponent from "../components/ProfileComponent";
import ExperienceComponent from '../components/ExperienceComponent';
import EducationComponent from '../components/EducationComponent';
import ProjectComponent from '../components/ProjectComponent';
import { getContent } from '../services/ContentService';
import { ContentCompound } from '../types/content';

type Contents = {
    experience: ContentCompound[],
    project: ContentCompound[],
    education: ContentCompound[]
}

function HomePage() {
    const HOME_TAB = 'home';
    const PROJECTS_TAB = 'projects';
    const EDUCATION_TAB = 'education';

    const [isLoading, setIsLoading] = useState(true);
    const [contents, setContents] = useState({} as Contents);
    const [activeTab, setActiveTab] = useState('home');
    const [searchEmb, setSearchEmb] = useState([]);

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
            <div className="col-start-1 col-end-13 md:col-end-5 lg:col-end-4 flex flex-col gap-y-4">
                <ProfileComponent onEmbUpdate={setSearchEmb} {...{isLoading}}/>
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
                        <div className="flex flex-row gap-x-4 md:gap-x-8 justify-center md:justify-start text-sm md:text-base font-medium">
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

                        { activeTab === HOME_TAB && <ExperienceComponent content={contents.experience} {...{searchEmb}} /> }
                        { activeTab === PROJECTS_TAB && <ProjectComponent content={contents.project} searchEmb={searchEmb} /> }
                        { activeTab === EDUCATION_TAB && <EducationComponent content={contents.education} searchEmb={searchEmb} /> }
                    </>
                }
            </div>
        </div>
    </>
    );
}

export default HomePage;