import { getEducationContent } from "../content/EducationContent";
import MyContentCompound from "../ui/MyContentCompound";

function EducationComponent() {
    const content = getEducationContent();
    const maxCompounds = content.length;
    const finished = true;

    return (
        <ol className="relative border-s border-gray-500">
            {content.map((compound, index) => <MyContentCompound key={index} {...{index, maxCompounds, finished, compound}} />)}
        </ol>
    );
}

export default EducationComponent;