import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faTriangleExclamation } from "@fortawesome/free-solid-svg-icons";
import SearchComponent from "./SearchComponent";


function ProfileComponent({ isLoading, onEmbUpdate }) {
    const isSearchUnderMaintainance = true;

    return (
    <>
        <div className="flex flex-col items-center gap-y-4">
            <img
                src={"/profile.png"}
                className="w-48 h-48 rounded-full border-2 border-gray-300 shadow-sm"
                alt="Profile image"
            />
            <div className="flex flex-col items-center gap-y-2">
                <span className="text-lg md:text-xl">Farham Ahmad</span>
                <p className="text-xs md:text-sm text-center">A software engineer who enjoys problem solving. </p>
                <div className="flex flex-row gap-x-2 md:gap-x-4 text-xs md:text-sm">
                    <a
                        href="https://github.com/ffarham"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        <img
                            src="/github-mark.png"
                            className="h-6 w-6 md:h-8 md:w-8"
                        />
                    </a>
                    <a
                        href="https://www.linkedin.com/in/farham-ahmad-419078205/"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        <img
                            src="/LI-In-Bug.png"
                            className="h-6 w-7 md:h-8 md:w-9"
                        />
                    </a>
                </div>
            </div>
            {
                !isLoading 
                && <>
                    {
                        !isSearchUnderMaintainance
                        ? <div className="w-full max-w-96">
                            <SearchComponent onEmbUpdate={onEmbUpdate} />
                        </div>
                        : <div className="flex flex-col items-center w-full max-w-96">
                            <div className="w-full max-w-96 pointer-events-none opacity-50">
                                <SearchComponent onEmbUpdate={onEmbUpdate} />
                            </div>
                            <div className="flex flex-row gap-x-2 items-center w-full text-yellow-600">
                                <FontAwesomeIcon icon={faTriangleExclamation} />
                                <p className="text-xs md:text-sm !text-yellow-600">Search is being upgraded!</p>
                            </div>
                        </div>
                    }
                </>
            }
        </div>
    </> 
    );
}

export default ProfileComponent;