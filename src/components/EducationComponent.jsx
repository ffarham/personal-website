import { getEducationContent } from "../content/EducationContent";
import MyContentCompound from "../ui/MyContentCompound";

function EducationComponent({ searchEmb }) {
    const content = getEducationContent();
    const maxCompounds = content.length;
    const stubTimeline = true;

    return (
        <ol className="relative border-s border-gray-500">
            {content.map((compound, index) => <MyContentCompound key={index} {...{index, maxCompounds, stubTimeline, compound, searchEmb}} />)}
        </ol>
    );
}

export default EducationComponent;