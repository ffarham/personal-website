import { useState } from 'react';

import ProfileComponent from "../components/ProfileComponent";

function HomePage() {
    const HOME_TAB = 'home';
    const PROJECTS_TAB = 'projects';
    const EDUCATION_TAB = 'education';

    const [activeTab, setActiveTab] = useState('home');

    return (
    <>
        <div className="grid grid-cols-12">
            <div className="col-start-1 col-end-13 md:col-end-5">
                <ProfileComponent />
            </div>
            <div className="col-start-1 md:col-start-6 col-end-13 mt-8 md:mt-0">
                <div className="flex flex-row gap-x-4 md:gap-x-8 justify-center md:justify-start text-sm md:text-md font-medium">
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
            </div>
        </div>
    </>
    );
}

export default HomePage;