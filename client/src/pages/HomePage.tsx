import ProfileComponent from "../components/ProfileComponent";
import SearchComponent from '../components/SearchComponent';
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faTriangleExclamation } from '@fortawesome/free-solid-svg-icons';


function HomePage() {

    const isSearchUnderMaintainance = false;

    return (
    <>
        <div className="grid grid-cols-12 flex-row">
            <div className="col-start-1 col-end-13 md:col-end-5 lg:col-end-4 flex flex-col gap-y-4 items-center md:self-start md:sticky md:top-12">
                <ProfileComponent />
            </div>
            <div className="col-start-1 col-end-13 md:col-start-6 md:col-end-12 lg:col-start-5 lg:col-end-11 mt-8 md:mt-0 ">
                <div className="col-start-1 col-end-13 md:col-start-6 md:col-end-12 lg:col-start-5 lg:col-end-11">
                    <div className="flex flex-row-reverse lg:gap-x-2">
                        <a
                            href="/articles"
                            className="text-sm md:text-base !text-blue-500 transition-colors duration-300 cursor-pointer hover:!text-blue-700 p-2"
                        >
                            Articles
                        </a>
                        <a
                            href="/timeline"
                            className="text-sm md:text-base !text-blue-500 transition-colors duration-300 cursor-pointer hover:!text-blue-700 p-2"
                        >
                            View Timeline
                        </a>
                    </div>
                </div>
                <div className="col-start-1 md:col-start-6 lg:col-start-5 col-end-13 flex flex-col gap-y-8 md:gap-y-12">
                    <div className="flex flex-col gap-y-4">
                        { 
                            !isSearchUnderMaintainance
                            ? <div className="w-full max-w-196">
                                <SearchComponent />
                            </div>
                            : <div className="flex flex-col items-center w-full">
                                <div className="w-full max-w-196 pointer-events-none opacity-50">
                                    <SearchComponent />
                                </div>
                                <div className="flex flex-row gap-x-2 items-center w-full max-w-196 text-yellow-600">
                                    <FontAwesomeIcon icon={faTriangleExclamation} />
                                    <p className="text-xs md:text-sm !text-yellow-600">Search is being upgraded!</p>
                                </div>
                            </div>
                        }
                    </div>
                </div>
            </div>
        </div>
    </>
    );
}

export default HomePage;