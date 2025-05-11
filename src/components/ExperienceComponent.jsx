import { getExperienceContent } from "../content/ExperienceContent";
import MyContentCompound from "../ui/MyContentCompound";

function ExperienceComponent({ searchEmb }) {
    const content = getExperienceContent();
    const maxCompounds = content.length;
    const finished = false;

    return (
        <ol className="relative border-s border-gray-500">  
            {content.map((compound, index) => {
                return <MyContentCompound key={index} {...{index, maxCompounds, finished, compound, searchEmb}} />
            })}                
        </ol>
    );
}

export default ExperienceComponent;